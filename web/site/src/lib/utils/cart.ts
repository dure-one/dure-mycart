/**
 * Utility for working with cart
 */

import { cartStore } from '$lib/stores/cart'
import type { Product, CartItem, ProductVariant, ScheduleConfig } from '$lib/types/models'

export function evalFormula(expr: string, vars: Record<string, number>): number {
  let sanitized = expr.replace(/[a-zA-Z_][a-zA-Z0-9_]*/g, (name) => String(vars[name] ?? 0))
  if (!/^[\d\s+\-*/().]+$/.test(sanitized)) return 0
  try {
    const result = Number(new Function('return ' + sanitized)())
    if (!isFinite(result) || isNaN(result)) return 0
    return Math.round(result * 10000) / 10000
  } catch {
    return 0
  }
}

export function computeScheduleExtraAmount(
  scheduleData?: Record<string, unknown>,
  scheduleConfig?: ScheduleConfig | null,
  basePrice?: number,
  extraVars?: Record<string, number>
): number {
  if (!scheduleData || !scheduleConfig?.fields) return 0
  let extra = 0
  for (const field of scheduleConfig.fields) {
    if (field.role === 'smallorder' || field.role === 'category') {
      const val = scheduleData[field.key]
      if (Array.isArray(val)) {
        for (const it of val as any[]) {
          extra += (it.unit_price ?? 0) * (it.quantity ?? 0)
        }
      }
    } else if (field.type === 'formula' && field.default_value) {
      const numVars: Record<string, number> = { price: basePrice ?? 0, ...extraVars }
      for (const f of scheduleConfig.fields) {
        if (f.type === 'number') {
          numVars[f.key] = Number(scheduleData[f.key] ?? 0)
        }
      }
      extra += evalFormula(field.default_value, numVars)
    }
  }
  // No formula but has address fields + distance available → price × distance_km
  const hasAddressRole = scheduleConfig.fields.some(f => f.role === 'address')
  const hasFormulaField = scheduleConfig.fields.some(f => f.type === 'formula' && f.default_value)
  if (hasAddressRole && !hasFormulaField && extraVars?.distance != null) {
    extra += (basePrice ?? 0) * extraVars.distance
  }
  return extra
}

/**
 * Always adds to cart (never removes). For schedule products without real variants,
 * uses a UUID variant_id so each schedule selection is a separate cart entry.
 */
export function addToCart(
  product: Product,
  selectedVariant?: ProductVariant | null,
  quantity: number = 1,
  scheduleData?: Record<string, unknown>,
  extraVars?: Record<string, number>
): void {
  const image = product.images?.[0] ? { name: product.images[0].name, ext: product.images[0].ext } : null
  const finalAmount = selectedVariant
    ? product.amount + selectedVariant.price_surcharge
    : product.amount
  const variantName = selectedVariant
    ? Object.entries(selectedVariant.option_values).map(([k, v]) => `${k}: ${v}`).join(', ')
    : undefined
  const scheduleExtra = computeScheduleExtraAmount(scheduleData, product.schedule_config, finalAmount, extraVars)

  // Schedule products without real variants: UUID = each selection → separate cart entry.
  const hasScheduleFields = !!(product.schedule_config?.fields?.length)
  const variant_id = selectedVariant?.id ?? (hasScheduleFields ? crypto.randomUUID() : undefined)

  cartStore.add({
    id: product.id,
    name: product.name,
    slug: product.slug,
    amount: finalAmount,
    quantity,
    image,
    variant_id,
    variant_name: variantName,
    digital: product.digital,
    schedule_data: scheduleData,
    schedule_config: product.schedule_config,
    schedule_extra_amount: scheduleExtra || undefined,
  })
}

/**
 * Toggles product in cart (adds or removes)
 * @param product - Product to add/remove
 * @param cartItems - Current cart items to check availability
 * @param selectedVariant - Selected variant (if product has variants)
 * @param quantity - Quantity to add (default: 1)
 */
export function toggleCartItem(
  product: Product,
  cartItems: CartItem[],
  selectedVariant?: ProductVariant | null,
  quantity: number = 1,
  scheduleData?: Record<string, unknown>
): void {
  // For products with variants, check if this specific variant is in cart
  const inCart = selectedVariant
    ? cartItems.some((item) => item.id === product.id && item.variant_id === selectedVariant.id)
    : cartItems.some((item) => item.id === product.id && !item.variant_id)

  if (inCart) {
    // Remove the specific variant or product
    if (selectedVariant) {
      cartStore.removeVariant(product.id, selectedVariant.id!)
    } else {
      cartStore.remove(product.id)
    }
  } else {
    const image = product.images?.[0] ? { name: product.images[0].name, ext: product.images[0].ext } : null

    // Calculate final price
    const finalAmount = selectedVariant
      ? product.amount + selectedVariant.price_surcharge
      : product.amount

    // Generate variant display name
    const variantName = selectedVariant
      ? Object.entries(selectedVariant.option_values)
          .map(([key, value]) => `${key}: ${value}`)
          .join(', ')
      : undefined

    const scheduleExtra = computeScheduleExtraAmount(scheduleData, product.schedule_config, finalAmount)
    const cartItem: CartItem = {
      id: product.id,
      name: product.name,
      slug: product.slug,
      amount: finalAmount,
      quantity,
      image,
      variant_id: selectedVariant?.id,
      variant_name: variantName,
      digital: product.digital,
      schedule_data: scheduleData,
      schedule_config: product.schedule_config,
      schedule_extra_amount: scheduleExtra || undefined,
    }

    cartStore.add(cartItem)
  }
}

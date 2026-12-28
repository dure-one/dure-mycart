<script lang="ts">
  import { fetchManifest, fetchSigungu, SearchIndex, roadAddr, lotAddr } from '@nikescar/postcode-kr-core'
  import type { PostcodeRecord, Manifest } from '@nikescar/postcode-kr-core'

  interface Props {
    value?: string
    onselect?: (addr: string) => void
  }
  let { value = $bindable(''), onselect }: Props = $props()

  const REPO = 'nikescar/postcode-kr'
  const SIDO_OPTIONS = [
    ['gangwon',         '강원특별자치도'],
    ['gyeonggi',        '경기도'],
    ['gyeongnam',       '경상남도'],
    ['gyeongbuk',       '경상북도'],
    ['daegu',           '대구광역시'],
    ['daejeon',         '대전광역시'],
    ['busan',           '부산광역시'],
    ['seoul',           '서울특별시'],
    ['sejong',          '세종특별자치시'],
    ['ulsan',           '울산광역시'],
    ['incheon',         '인천광역시'],
    ['jeonnam-gwangju', '전남광주통합특별시'],
    ['jeonbuk',         '전북특별자치도'],
    ['jeju',            '제주특별자치도'],
    ['chungnam',        '충청남도'],
    ['chungbuk',        '충청북도'],
  ] as const

  let open = $state(false)
  let manifest = $state<Manifest | null>(null)
  let selectedSido = $state('')
  let selectedSigungu = $state('')
  let searchQuery = $state('')
  let results = $state<PostcodeRecord[]>([])
  let status = $state('시/도 → 시/군/구를 선택하세요.')
  let searchDisabled = $state(true)
  let idx: SearchIndex | null = null
  let searchTimer: ReturnType<typeof setTimeout> | null = null

  const sigunguList = $derived(
    manifest && selectedSido ? (manifest[selectedSido] ?? []) : []
  )

  async function loadManifest() {
    if (manifest) return
    try {
      manifest = await fetchManifest(REPO)
    } catch {
      status = '매니페스트 로드 실패.'
    }
  }

  function onSidoChange(e: Event) {
    const val = (e.target as HTMLSelectElement).value
    selectedSido = val
    selectedSigungu = ''
    searchDisabled = true
    searchQuery = ''
    results = []
    idx = null
    status = val ? '시/군/구를 선택하세요.' : '시/도 → 시/군/구를 선택하세요.'
  }

  async function onSigunguChange(e: Event) {
    const val = (e.target as HTMLSelectElement).value
    selectedSigungu = val
    if (!selectedSido || !val) return
    status = `${val} 데이터 로딩 중…`
    searchDisabled = true
    results = []
    idx = null
    try {
      const recs = await fetchSigungu(REPO, selectedSido, val)
      idx = new SearchIndex(recs)
      status = `${recs.length.toLocaleString()}개 주소 로드 완료. 검색어를 입력하세요.`
      searchDisabled = false
    } catch (err) {
      status = `오류: ${(err as Error).message}`
    }
  }

  function onSearchInput(e: Event) {
    const q = (e.target as HTMLInputElement).value
    searchQuery = q
    if (searchTimer) clearTimeout(searchTimer)
    searchTimer = setTimeout(() => {
      if (!q.trim() || !idx) { results = []; return }
      const hits = idx.search(q.trim(), { limit: 300 })
      results = hits.slice(0, 100)
      status = hits.length
        ? `${hits.length.toLocaleString()}개 결과${hits.length > 100 ? ' (상위 100개 표시)' : ''}.`
        : '결과 없음.'
    }, 180)
  }

  function handleSelect(r: PostcodeRecord) {
    const addr = `[${r.z}] ${roadAddr(r)}`
    value = addr
    onselect?.(addr)
    open = false
    selectedSido = ''
    selectedSigungu = ''
    searchQuery = ''
    results = []
    idx = null
    status = '시/도 → 시/군/구를 선택하세요.'
    searchDisabled = true
  }

  async function toggleOpen() {
    open = !open
    if (open) await loadManifest()
  }
</script>

<div class="space-y-1">
  <div class="flex gap-1">
    <input
      type="text"
      class="flex-1 border-4 border-black bg-white px-3 py-2 text-sm"
      bind:value
      placeholder="주소를 검색하세요"
      readonly
    />
    <button
      type="button"
      class="shrink-0 border-4 border-black bg-white px-2 py-2 text-xs font-black hover:-translate-x-0.5 hover:-translate-y-0.5 hover:shadow-[4px_4px_0px_0px_rgba(0,0,0,1)]"
      onclick={toggleOpen}
      aria-label="주소 검색"
    >
      🔍
    </button>
  </div>

  {#if open}
    <div class="border-4 border-black bg-white p-3 space-y-2">
      <div class="flex gap-2 flex-wrap">
        <select
          class="border-4 border-black bg-white px-2 py-1 text-sm"
          aria-label="시도"
          value={selectedSido}
          onchange={onSidoChange}
        >
          <option value="">시/도 선택</option>
          {#each SIDO_OPTIONS as [key, label]}
            <option value={key}>{label}</option>
          {/each}
        </select>
        <select
          class="border-4 border-black bg-white px-2 py-1 text-sm disabled:opacity-50"
          aria-label="시군구"
          disabled={!selectedSido}
          value={selectedSigungu}
          onchange={onSigunguChange}
        >
          <option value="">시/군/구 선택</option>
          {#each sigunguList as sg}
            <option value={sg}>{sg}</option>
          {/each}
        </select>
        <input
          type="search"
          class="flex-1 min-w-40 border-4 border-black bg-white px-2 py-1 text-sm disabled:opacity-50"
          aria-label="주소 검색"
          placeholder="도로명, 동명, 건물명, 우편번호..."
          disabled={searchDisabled}
          value={searchQuery}
          oninput={onSearchInput}
        />
      </div>
      <p class="text-xs text-gray-400">{status}</p>
      {#if results.length > 0}
        <ul class="max-h-60 overflow-y-auto space-y-1 list-none p-0 m-0">
          {#each results as r, i (i)}
            <li>
              <button
                type="button"
                class="w-full text-left border-4 border-black bg-white px-3 py-2 text-sm font-black hover:bg-yellow-300"
                onclick={() => handleSelect(r)}
              >
                <span class="font-black text-red-600">{r.z}</span>
                <span class="ml-2 text-sm">{roadAddr(r)}</span>
                {#if r.n}<span class="ml-1 text-xs text-blue-500">{r.n}</span>{/if}
                <div class="text-xs text-gray-400">{lotAddr(r)}</div>
              </button>
            </li>
          {/each}
        </ul>
      {/if}
    </div>
  {/if}
</div>

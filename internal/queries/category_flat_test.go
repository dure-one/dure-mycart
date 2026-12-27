package queries

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListAllCategoriesFlat_Empty(t *testing.T) {
	db, ctx := bootstrap(t)

	sys, err := db.AddCategorySystem(ctx, "flat-test-empty")
	require.NoError(t, err)

	flat, err := db.ListAllCategoriesFlat(ctx, sys.ID)
	require.NoError(t, err)
	assert.Empty(t, flat)
}

func TestListAllCategoriesFlat_RootOnly(t *testing.T) {
	db, ctx := bootstrap(t)

	sys, err := db.AddCategorySystem(ctx, "flat-test-roots")
	require.NoError(t, err)

	_, err = db.AddCategory(ctx, sys.ID, nil, "Alpha")
	require.NoError(t, err)
	_, err = db.AddCategory(ctx, sys.ID, nil, "Beta")
	require.NoError(t, err)

	flat, err := db.ListAllCategoriesFlat(ctx, sys.ID)
	require.NoError(t, err)
	require.Len(t, flat, 2)
	for _, c := range flat {
		assert.Equal(t, 0, c.Depth)
	}
}

func TestListAllCategoriesFlat_Nested(t *testing.T) {
	db, ctx := bootstrap(t)

	sys, err := db.AddCategorySystem(ctx, "flat-test-nested")
	require.NoError(t, err)

	root, err := db.AddCategory(ctx, sys.ID, nil, "Root")
	require.NoError(t, err)
	child, err := db.AddCategory(ctx, sys.ID, &root.ID, "Child")
	require.NoError(t, err)
	_, err = db.AddCategory(ctx, sys.ID, &child.ID, "Grandchild")
	require.NoError(t, err)

	flat, err := db.ListAllCategoriesFlat(ctx, sys.ID)
	require.NoError(t, err)
	require.Len(t, flat, 3)

	depths := map[string]int{}
	for _, c := range flat {
		depths[c.Name] = c.Depth
	}
	assert.Equal(t, 0, depths["Root"])
	assert.Equal(t, 1, depths["Child"])
	assert.Equal(t, 2, depths["Grandchild"])
}

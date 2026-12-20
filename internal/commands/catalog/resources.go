package catalog

import (
	"io"
	"net/http"

	"github.com/damione1/mealie-cli/internal/cmdutil"
	"github.com/damione1/mealie-cli/internal/mealie"
)

var foods = resource{
	columns:   cmdutil.Columns{"id", "name", "pluralName", "label.name"},
	listID:    "get_all_api_foods_get",
	getID:     "get_one_api_foods__item_id__get",
	createID:  "create_one_api_foods_post",
	updateID:  "update_one_api_foods__item_id__put",
	deleteID:  "delete_one_api_foods__item_id__delete",
	emptyID:   "get_all_empty_api_foods_empty_get",
	mergeID:   "merge_one_api_foods_merge_put",
	seedID:    "seed_foods_api_groups_seeders_foods_post",
	mergeFrom: "fromFood",
	mergeTo:   "toFood",
	list: func(env *cmdutil.Env, search *string, p *cmdutil.PageFlags) (cmdutil.Fetch, error) {
		params := &mealie.GetAllApiFoodsGetParams{Search: search}
		if err := p.Fill(params); err != nil {
			return nil, err
		}
		return func(edit mealie.RequestEditorFn) (*http.Response, error) {
			return env.Client().GetAllApiFoodsGet(env.Ctx, params, edit)
		}, nil
	},
	get: func(env *cmdutil.Env, id string) (*http.Response, error) {
		return env.Client().GetOneApiFoodsItemIdGet(env.Ctx, id, nil)
	},
	create: func(env *cmdutil.Env, body io.Reader) (*http.Response, error) {
		return env.Client().CreateOneApiFoodsPostWithBody(env.Ctx, nil, cmdutil.JSON, body)
	},
	update: func(env *cmdutil.Env, id string, body io.Reader) (*http.Response, error) {
		return env.Client().UpdateOneApiFoodsItemIdPutWithBody(env.Ctx, id, nil, cmdutil.JSON, body)
	},
	delete: func(env *cmdutil.Env, id string) (*http.Response, error) {
		return env.Client().DeleteOneApiFoodsItemIdDelete(env.Ctx, id, nil)
	},
	empty: func(env *cmdutil.Env) (*http.Response, error) {
		return env.Client().GetAllEmptyApiFoodsEmptyGet(env.Ctx, nil)
	},
	merge: func(env *cmdutil.Env, body io.Reader) (*http.Response, error) {
		return env.Client().MergeOneApiFoodsMergePutWithBody(env.Ctx, nil, cmdutil.JSON, body)
	},
	seed: func(env *cmdutil.Env, body io.Reader) (*http.Response, error) {
		return env.Client().SeedFoodsApiGroupsSeedersFoodsPostWithBody(env.Ctx, nil, cmdutil.JSON, body)
	},
}

var units = resource{
	columns:   cmdutil.Columns{"id", "name", "abbreviation", "pluralName"},
	listID:    "get_all_api_units_get",
	getID:     "get_one_api_units__item_id__get",
	createID:  "create_one_api_units_post",
	updateID:  "update_one_api_units__item_id__put",
	deleteID:  "delete_one_api_units__item_id__delete",
	mergeID:   "merge_one_api_units_merge_put",
	seedID:    "seed_units_api_groups_seeders_units_post",
	mergeFrom: "fromUnit",
	mergeTo:   "toUnit",
	list: func(env *cmdutil.Env, search *string, p *cmdutil.PageFlags) (cmdutil.Fetch, error) {
		params := &mealie.GetAllApiUnitsGetParams{Search: search}
		if err := p.Fill(params); err != nil {
			return nil, err
		}
		return func(edit mealie.RequestEditorFn) (*http.Response, error) {
			return env.Client().GetAllApiUnitsGet(env.Ctx, params, edit)
		}, nil
	},
	get: func(env *cmdutil.Env, id string) (*http.Response, error) {
		return env.Client().GetOneApiUnitsItemIdGet(env.Ctx, id, nil)
	},
	create: func(env *cmdutil.Env, body io.Reader) (*http.Response, error) {
		return env.Client().CreateOneApiUnitsPostWithBody(env.Ctx, nil, cmdutil.JSON, body)
	},
	update: func(env *cmdutil.Env, id string, body io.Reader) (*http.Response, error) {
		return env.Client().UpdateOneApiUnitsItemIdPutWithBody(env.Ctx, id, nil, cmdutil.JSON, body)
	},
	delete: func(env *cmdutil.Env, id string) (*http.Response, error) {
		return env.Client().DeleteOneApiUnitsItemIdDelete(env.Ctx, id, nil)
	},
	merge: func(env *cmdutil.Env, body io.Reader) (*http.Response, error) {
		return env.Client().MergeOneApiUnitsMergePutWithBody(env.Ctx, nil, cmdutil.JSON, body)
	},
	seed: func(env *cmdutil.Env, body io.Reader) (*http.Response, error) {
		return env.Client().SeedUnitsApiGroupsSeedersUnitsPostWithBody(env.Ctx, nil, cmdutil.JSON, body)
	},
}

var labels = resource{
	columns:   cmdutil.Columns{"id", "name", "color"},
	listID:    "get_all_api_groups_labels_get",
	getID:     "get_one_api_groups_labels__item_id__get",
	createID:  "create_one_api_groups_labels_post",
	updateID:  "update_one_api_groups_labels__item_id__put",
	deleteID:  "delete_one_api_groups_labels__item_id__delete",
	emptyID:   "get_all_empty_api_groups_labels_empty_get",
	mergeID:   "merge_labels_api_groups_labels_merge_post",
	mergeFrom: "fromId",
	mergeTo:   "toId",
	list: func(env *cmdutil.Env, search *string, p *cmdutil.PageFlags) (cmdutil.Fetch, error) {
		params := &mealie.GetAllApiGroupsLabelsGetParams{Search: search}
		if err := p.Fill(params); err != nil {
			return nil, err
		}
		return func(edit mealie.RequestEditorFn) (*http.Response, error) {
			return env.Client().GetAllApiGroupsLabelsGet(env.Ctx, params, edit)
		}, nil
	},
	get: func(env *cmdutil.Env, id string) (*http.Response, error) {
		return env.Client().GetOneApiGroupsLabelsItemIdGet(env.Ctx, id, nil)
	},
	create: func(env *cmdutil.Env, body io.Reader) (*http.Response, error) {
		return env.Client().CreateOneApiGroupsLabelsPostWithBody(env.Ctx, nil, cmdutil.JSON, body)
	},
	update: func(env *cmdutil.Env, id string, body io.Reader) (*http.Response, error) {
		return env.Client().UpdateOneApiGroupsLabelsItemIdPutWithBody(env.Ctx, id, nil, cmdutil.JSON, body)
	},
	delete: func(env *cmdutil.Env, id string) (*http.Response, error) {
		return env.Client().DeleteOneApiGroupsLabelsItemIdDelete(env.Ctx, id, nil)
	},
	empty: func(env *cmdutil.Env) (*http.Response, error) {
		return env.Client().GetAllEmptyApiGroupsLabelsEmptyGet(env.Ctx, nil)
	},
	merge: func(env *cmdutil.Env, body io.Reader) (*http.Response, error) {
		return env.Client().MergeLabelsApiGroupsLabelsMergePostWithBody(env.Ctx, nil, cmdutil.JSON, body)
	},
}

var tags = resource{
	columns:   cmdutil.Columns{"id", "slug", "name"},
	listID:    "get_all_api_organizers_tags_get",
	getID:     "get_one_api_organizers_tags__item_id__get",
	createID:  "create_one_api_organizers_tags_post",
	updateID:  "update_one_api_organizers_tags__item_id__put",
	deleteID:  "delete_recipe_tag_api_organizers_tags__item_id__delete",
	emptyID:   "get_empty_tags_api_organizers_tags_empty_get",
	mergeID:   "merge_tags_api_organizers_tags_merge_post",
	slugID:    "get_one_by_slug_api_organizers_tags_slug__tag_slug__get",
	mergeFrom: "fromId",
	mergeTo:   "toId",
	list: func(env *cmdutil.Env, search *string, p *cmdutil.PageFlags) (cmdutil.Fetch, error) {
		params := &mealie.GetAllApiOrganizersTagsGetParams{Search: search}
		if err := p.Fill(params); err != nil {
			return nil, err
		}
		return func(edit mealie.RequestEditorFn) (*http.Response, error) {
			return env.Client().GetAllApiOrganizersTagsGet(env.Ctx, params, edit)
		}, nil
	},
	get: func(env *cmdutil.Env, id string) (*http.Response, error) {
		return env.Client().GetOneApiOrganizersTagsItemIdGet(env.Ctx, id, nil)
	},
	create: func(env *cmdutil.Env, body io.Reader) (*http.Response, error) {
		return env.Client().CreateOneApiOrganizersTagsPostWithBody(env.Ctx, nil, cmdutil.JSON, body)
	},
	update: func(env *cmdutil.Env, id string, body io.Reader) (*http.Response, error) {
		return env.Client().UpdateOneApiOrganizersTagsItemIdPutWithBody(env.Ctx, id, nil, cmdutil.JSON, body)
	},
	delete: func(env *cmdutil.Env, id string) (*http.Response, error) {
		return env.Client().DeleteRecipeTagApiOrganizersTagsItemIdDelete(env.Ctx, id, nil)
	},
	empty: func(env *cmdutil.Env) (*http.Response, error) {
		return env.Client().GetEmptyTagsApiOrganizersTagsEmptyGet(env.Ctx, nil)
	},
	merge: func(env *cmdutil.Env, body io.Reader) (*http.Response, error) {
		return env.Client().MergeTagsApiOrganizersTagsMergePostWithBody(env.Ctx, nil, cmdutil.JSON, body)
	},
	slug: func(env *cmdutil.Env, slug string) (*http.Response, error) {
		return env.Client().GetOneBySlugApiOrganizersTagsSlugTagSlugGet(env.Ctx, slug, nil)
	},
}

var categories = resource{
	columns:   cmdutil.Columns{"id", "slug", "name"},
	listID:    "get_all_api_organizers_categories_get",
	getID:     "get_one_api_organizers_categories__item_id__get",
	createID:  "create_one_api_organizers_categories_post",
	updateID:  "update_one_api_organizers_categories__item_id__put",
	deleteID:  "delete_one_api_organizers_categories__item_id__delete",
	emptyID:   "get_all_empty_api_organizers_categories_empty_get",
	mergeID:   "merge_categories_api_organizers_categories_merge_post",
	slugID:    "get_one_by_slug_api_organizers_categories_slug__category_slug__get",
	mergeFrom: "fromId",
	mergeTo:   "toId",
	list: func(env *cmdutil.Env, search *string, p *cmdutil.PageFlags) (cmdutil.Fetch, error) {
		params := &mealie.GetAllApiOrganizersCategoriesGetParams{Search: search}
		if err := p.Fill(params); err != nil {
			return nil, err
		}
		return func(edit mealie.RequestEditorFn) (*http.Response, error) {
			return env.Client().GetAllApiOrganizersCategoriesGet(env.Ctx, params, edit)
		}, nil
	},
	get: func(env *cmdutil.Env, id string) (*http.Response, error) {
		return env.Client().GetOneApiOrganizersCategoriesItemIdGet(env.Ctx, id, nil)
	},
	create: func(env *cmdutil.Env, body io.Reader) (*http.Response, error) {
		return env.Client().CreateOneApiOrganizersCategoriesPostWithBody(env.Ctx, nil, cmdutil.JSON, body)
	},
	update: func(env *cmdutil.Env, id string, body io.Reader) (*http.Response, error) {
		return env.Client().UpdateOneApiOrganizersCategoriesItemIdPutWithBody(env.Ctx, id, nil, cmdutil.JSON, body)
	},
	delete: func(env *cmdutil.Env, id string) (*http.Response, error) {
		return env.Client().DeleteOneApiOrganizersCategoriesItemIdDelete(env.Ctx, id, nil)
	},
	empty: func(env *cmdutil.Env) (*http.Response, error) {
		return env.Client().GetAllEmptyApiOrganizersCategoriesEmptyGet(env.Ctx, nil)
	},
	merge: func(env *cmdutil.Env, body io.Reader) (*http.Response, error) {
		return env.Client().MergeCategoriesApiOrganizersCategoriesMergePostWithBody(env.Ctx, nil, cmdutil.JSON, body)
	},
	slug: func(env *cmdutil.Env, slug string) (*http.Response, error) {
		return env.Client().GetOneBySlugApiOrganizersCategoriesSlugCategorySlugGet(env.Ctx, slug, nil)
	},
}

var tools = resource{
	columns:   cmdutil.Columns{"id", "slug", "name"},
	listID:    "get_all_api_organizers_tools_get",
	getID:     "get_one_api_organizers_tools__item_id__get",
	createID:  "create_one_api_organizers_tools_post",
	updateID:  "update_one_api_organizers_tools__item_id__put",
	deleteID:  "delete_one_api_organizers_tools__item_id__delete",
	emptyID:   "get_all_empty_api_organizers_tools_empty_get",
	mergeID:   "merge_tools_api_organizers_tools_merge_post",
	slugID:    "get_one_by_slug_api_organizers_tools_slug__tool_slug__get",
	mergeFrom: "fromId",
	mergeTo:   "toId",
	list: func(env *cmdutil.Env, search *string, p *cmdutil.PageFlags) (cmdutil.Fetch, error) {
		params := &mealie.GetAllApiOrganizersToolsGetParams{Search: search}
		if err := p.Fill(params); err != nil {
			return nil, err
		}
		return func(edit mealie.RequestEditorFn) (*http.Response, error) {
			return env.Client().GetAllApiOrganizersToolsGet(env.Ctx, params, edit)
		}, nil
	},
	get: func(env *cmdutil.Env, id string) (*http.Response, error) {
		return env.Client().GetOneApiOrganizersToolsItemIdGet(env.Ctx, id, nil)
	},
	create: func(env *cmdutil.Env, body io.Reader) (*http.Response, error) {
		return env.Client().CreateOneApiOrganizersToolsPostWithBody(env.Ctx, nil, cmdutil.JSON, body)
	},
	update: func(env *cmdutil.Env, id string, body io.Reader) (*http.Response, error) {
		return env.Client().UpdateOneApiOrganizersToolsItemIdPutWithBody(env.Ctx, id, nil, cmdutil.JSON, body)
	},
	delete: func(env *cmdutil.Env, id string) (*http.Response, error) {
		return env.Client().DeleteOneApiOrganizersToolsItemIdDelete(env.Ctx, id, nil)
	},
	empty: func(env *cmdutil.Env) (*http.Response, error) {
		return env.Client().GetAllEmptyApiOrganizersToolsEmptyGet(env.Ctx, nil)
	},
	merge: func(env *cmdutil.Env, body io.Reader) (*http.Response, error) {
		return env.Client().MergeToolsApiOrganizersToolsMergePostWithBody(env.Ctx, nil, cmdutil.JSON, body)
	},
	slug: func(env *cmdutil.Env, slug string) (*http.Response, error) {
		return env.Client().GetOneBySlugApiOrganizersToolsSlugToolSlugGet(env.Ctx, slug, nil)
	},
}

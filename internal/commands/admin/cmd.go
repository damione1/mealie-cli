// Package admin implements "mealie admin": server administration. Every operation needs an admin API token.
package admin

import (
	"io"
	"net/http"
	"strings"

	"github.com/damione1/mealie-cli/internal/cmdutil"
	"github.com/damione1/mealie-cli/internal/mealie"
)

// Cmd is the "mealie admin" command group.
type Cmd struct {
	About       AboutCmd       `cmd:"" help:"Server information, configuration check and statistics."`
	Backup      BackupCmd      `cmd:"" help:"Server backups."`
	Debug       DebugCmd       `cmd:"" help:"Debugging tools."`
	Email       EmailCmd       `cmd:"" help:"Email configuration check and test."`
	Maintenance MaintenanceCmd `cmd:"" help:"Storage details and cleanup tasks."`
	Group       GroupCmd       `cmd:"" help:"All groups of the server."`
	Household   HouseholdCmd   `cmd:"" help:"All households of the server."`
	User        UserCmd        `cmd:"" help:"All users of the server."`
	AI          AICmd          `cmd:"" name:"ai" help:"AI providers and prompts of any group."`
}

// call checks that an API key is configured, then runs one request and prints its response.
func call(env *cmdutil.Env, do func(c *mealie.Client) (*http.Response, error)) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(do(env.Client()))
}

// sendJSON is call for operations with a JSON body built from --data and field flags.
func sendJSON(env *cmdutil.Env, d *cmdutil.DataFlags, fields cmdutil.Fields, do func(c *mealie.Client, body io.Reader) (*http.Response, error)) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	body, err := d.Body(env, fields)
	if err != nil {
		return err
	}
	return env.Print(do(env.Client(), cmdutil.Reader(body)))
}

// update runs read merge write (or a plain PUT with --replace) after the auth check.
func update(env *cmdutil.Env, u *cmdutil.UpdateFlags, fields cmdutil.Fields, get func(c *mealie.Client) (*http.Response, error), put func(c *mealie.Client, body io.Reader) (*http.Response, error)) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	c := env.Client()
	return env.Update(u, fields,
		func() (*http.Response, error) { return get(c) },
		func(body io.Reader) (*http.Response, error) { return put(c, body) })
}

// readSecretStdin reads a secret passed on stdin, so it never shows in the process list.
func readSecretStdin(env *cmdutil.Env, d *cmdutil.DataFlags, flag string) (*string, error) {
	if d.Data == "-" {
		return nil, cmdutil.Usagef("--%s and --data - both read stdin, use --data @FILE or --file", flag)
	}
	b, err := io.ReadAll(env.Stdin)
	if err != nil {
		return nil, cmdutil.Internalf("reading stdin: %v", err)
	}
	s := strings.TrimRight(string(b), "\r\n")
	if s == "" {
		return nil, cmdutil.Usagef("--%s: stdin is empty", flag)
	}
	return &s, nil
}

// AboutCmd is "mealie admin about".
type AboutCmd struct {
	Info  AboutInfoCmd  `cmd:"" help:"Server version, build and settings."`
	Check AboutCheckCmd `cmd:"" help:"Check the server configuration (email, LDAP, base URL, secrets)."`
	Stats AboutStatsCmd `cmd:"" help:"Counts of recipes, users, groups, households, categories and tags."`
}

// AboutInfoCmd is "mealie admin about info".
type AboutInfoCmd struct{}

func (c *AboutInfoCmd) OperationIDs() []string { return []string{"get_app_info_api_admin_about_get"} }

func (c *AboutInfoCmd) Run(env *cmdutil.Env) error {
	return call(env, func(m *mealie.Client) (*http.Response, error) {
		return m.GetAppInfoApiAdminAboutGet(env.Ctx, nil)
	})
}

// AboutCheckCmd is "mealie admin about check".
type AboutCheckCmd struct{}

func (c *AboutCheckCmd) OperationIDs() []string {
	return []string{"check_app_config_api_admin_about_check_get"}
}

func (c *AboutCheckCmd) Run(env *cmdutil.Env) error {
	return call(env, func(m *mealie.Client) (*http.Response, error) {
		return m.CheckAppConfigApiAdminAboutCheckGet(env.Ctx, nil)
	})
}

// AboutStatsCmd is "mealie admin about stats".
type AboutStatsCmd struct{}

func (c *AboutStatsCmd) OperationIDs() []string {
	return []string{"get_app_statistics_api_admin_about_statistics_get"}
}

func (c *AboutStatsCmd) Run(env *cmdutil.Env) error {
	return call(env, func(m *mealie.Client) (*http.Response, error) {
		return m.GetAppStatisticsApiAdminAboutStatisticsGet(env.Ctx, nil)
	})
}

// BackupCmd is "mealie admin backup".
type BackupCmd struct {
	List    BackupListCmd    `cmd:"" help:"List backup archives."`
	Get     BackupGetCmd     `cmd:"" help:"Get a file token for a backup; download it with 'mealie media download --token'."`
	Create  BackupCreateCmd  `cmd:"" help:"Create a backup of the server now."`
	Upload  BackupUploadCmd  `cmd:"" help:"Upload a backup archive (zip)."`
	Delete  BackupDeleteCmd  `cmd:"" help:"Delete a backup archive."`
	Restore BackupRestoreCmd `cmd:"" help:"Restore the server from a backup archive, replacing all data."`
}

// BackupListCmd is "mealie admin backup list".
type BackupListCmd struct{}

func (c *BackupListCmd) OperationIDs() []string { return []string{"get_all_api_admin_backups_get"} }

func (c *BackupListCmd) Run(env *cmdutil.Env) error {
	return call(env, func(m *mealie.Client) (*http.Response, error) {
		return m.GetAllApiAdminBackupsGet(env.Ctx, nil)
	})
}

// BackupGetCmd is "mealie admin backup get <file-name>".
type BackupGetCmd struct {
	FileName string `arg:"" name:"file-name" help:"Backup file name."`
}

func (c *BackupGetCmd) OperationIDs() []string {
	return []string{"get_one_api_admin_backups__file_name__get"}
}

func (c *BackupGetCmd) Run(env *cmdutil.Env) error {
	return call(env, func(m *mealie.Client) (*http.Response, error) {
		return m.GetOneApiAdminBackupsFileNameGet(env.Ctx, c.FileName, nil)
	})
}

// BackupCreateCmd is "mealie admin backup create".
type BackupCreateCmd struct{}

func (c *BackupCreateCmd) OperationIDs() []string {
	return []string{"create_one_api_admin_backups_post"}
}

func (c *BackupCreateCmd) Run(env *cmdutil.Env) error {
	return call(env, func(m *mealie.Client) (*http.Response, error) {
		return m.CreateOneApiAdminBackupsPost(env.Ctx, nil)
	})
}

// BackupUploadCmd is "mealie admin backup upload <file>".
type BackupUploadCmd struct {
	Archive string `arg:"" name:"file" type:"existingfile" help:"Backup archive to upload."`
}

func (c *BackupUploadCmd) OperationIDs() []string {
	return []string{"upload_one_api_admin_backups_upload_post"}
}

func (c *BackupUploadCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	ct, body, err := cmdutil.Multipart(cmdutil.FilePart("archive", c.Archive))
	if err != nil {
		return err
	}
	return env.Print(env.Client().UploadOneApiAdminBackupsUploadPostWithBody(env.Ctx, nil, ct, body))
}

// BackupDeleteCmd is "mealie admin backup delete <file-name> --yes".
type BackupDeleteCmd struct {
	FileName string `arg:"" name:"file-name" help:"Backup file name."`
	cmdutil.YesFlag
}

func (c *BackupDeleteCmd) OperationIDs() []string {
	return []string{"delete_one_api_admin_backups__file_name__delete"}
}

func (c *BackupDeleteCmd) Run(env *cmdutil.Env) error {
	if err := c.Confirm("deleting a backup"); err != nil {
		return err
	}
	return call(env, func(m *mealie.Client) (*http.Response, error) {
		return m.DeleteOneApiAdminBackupsFileNameDelete(env.Ctx, c.FileName, nil)
	})
}

// BackupRestoreCmd is "mealie admin backup restore <file-name> --yes".
type BackupRestoreCmd struct {
	FileName string `arg:"" name:"file-name" help:"Backup file name."`
	cmdutil.YesFlag
}

func (c *BackupRestoreCmd) OperationIDs() []string {
	return []string{"import_one_api_admin_backups__file_name__restore_post"}
}

func (c *BackupRestoreCmd) Run(env *cmdutil.Env) error {
	if err := c.Confirm("restoring a backup"); err != nil {
		return err
	}
	return call(env, func(m *mealie.Client) (*http.Response, error) {
		return m.ImportOneApiAdminBackupsFileNameRestorePost(env.Ctx, c.FileName, nil)
	})
}

// DebugCmd is "mealie admin debug".
type DebugCmd struct {
	AI DebugAICmd `cmd:"" name:"ai" help:"Send a test request to an AI provider, optionally with an image."`
}

// DebugAICmd is "mealie admin debug ai <provider-id> [--image FILE]".
type DebugAICmd struct {
	ProviderID string `arg:"" name:"provider-id" help:"AI provider id."`
	Image      string `name:"image" type:"existingfile" placeholder:"FILE" help:"Image to send with the test request."`
}

func (c *DebugAICmd) OperationIDs() []string {
	return []string{"debug_openai_api_admin_debug_openai__provider_id__post"}
}

func (c *DebugAICmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	var parts []cmdutil.Part
	if c.Image != "" {
		parts = append(parts, cmdutil.FilePart("image", c.Image))
	}
	ct, body, err := cmdutil.Multipart(parts...)
	if err != nil {
		return err
	}
	return env.Print(env.Client().DebugOpenaiApiAdminDebugOpenaiProviderIdPostWithBody(env.Ctx, c.ProviderID, nil, ct, body))
}

// EmailCmd is "mealie admin email".
type EmailCmd struct {
	Check EmailCheckCmd `cmd:"" help:"Report whether SMTP is configured."`
	Test  EmailTestCmd  `cmd:"" help:"Send a test email."`
}

// EmailCheckCmd is "mealie admin email check".
type EmailCheckCmd struct{}

func (c *EmailCheckCmd) OperationIDs() []string {
	return []string{"check_email_config_api_admin_email_get"}
}

func (c *EmailCheckCmd) Run(env *cmdutil.Env) error {
	return call(env, func(m *mealie.Client) (*http.Response, error) {
		return m.CheckEmailConfigApiAdminEmailGet(env.Ctx, nil)
	})
}

// EmailTestCmd is "mealie admin email test --to EMAIL".
type EmailTestCmd struct {
	To string `name:"to" required:"" placeholder:"EMAIL" help:"Recipient address."`
}

func (c *EmailTestCmd) OperationIDs() []string {
	return []string{"send_test_email_api_admin_email_post"}
}

func (c *EmailTestCmd) Run(env *cmdutil.Env) error {
	return call(env, func(m *mealie.Client) (*http.Response, error) {
		return m.SendTestEmailApiAdminEmailPostWithBody(env.Ctx, nil, cmdutil.JSON, cmdutil.Reader(map[string]any{"email": c.To}))
	})
}

// MaintenanceCmd is "mealie admin maintenance".
type MaintenanceCmd struct {
	Summary            MaintenanceSummaryCmd `cmd:"" help:"Data directory size and cleanable file counts."`
	Storage            MaintenanceStorageCmd `cmd:"" help:"Storage usage by folder."`
	CleanImages        CleanImagesCmd        `cmd:"" name:"clean-images" help:"Delete unused and converted recipe images."`
	CleanRecipeFolders CleanRecipeFoldersCmd `cmd:"" name:"clean-recipe-folders" help:"Delete recipe folders that belong to no recipe."`
	CleanTemp          CleanTempCmd          `cmd:"" name:"clean-temp" help:"Delete temporary files."`
}

// MaintenanceSummaryCmd is "mealie admin maintenance summary".
type MaintenanceSummaryCmd struct{}

func (c *MaintenanceSummaryCmd) OperationIDs() []string {
	return []string{"get_maintenance_summary_api_admin_maintenance_get"}
}

func (c *MaintenanceSummaryCmd) Run(env *cmdutil.Env) error {
	return call(env, func(m *mealie.Client) (*http.Response, error) {
		return m.GetMaintenanceSummaryApiAdminMaintenanceGet(env.Ctx, nil)
	})
}

// MaintenanceStorageCmd is "mealie admin maintenance storage".
type MaintenanceStorageCmd struct{}

func (c *MaintenanceStorageCmd) OperationIDs() []string {
	return []string{"get_storage_details_api_admin_maintenance_storage_get"}
}

func (c *MaintenanceStorageCmd) Run(env *cmdutil.Env) error {
	return call(env, func(m *mealie.Client) (*http.Response, error) {
		return m.GetStorageDetailsApiAdminMaintenanceStorageGet(env.Ctx, nil)
	})
}

// CleanImagesCmd is "mealie admin maintenance clean-images --yes".
type CleanImagesCmd struct {
	cmdutil.YesFlag
}

func (c *CleanImagesCmd) OperationIDs() []string {
	return []string{"clean_images_api_admin_maintenance_clean_images_post"}
}

func (c *CleanImagesCmd) Run(env *cmdutil.Env) error {
	if err := c.Confirm("cleaning images"); err != nil {
		return err
	}
	return call(env, func(m *mealie.Client) (*http.Response, error) {
		return m.CleanImagesApiAdminMaintenanceCleanImagesPost(env.Ctx, nil)
	})
}

// CleanRecipeFoldersCmd is "mealie admin maintenance clean-recipe-folders --yes".
type CleanRecipeFoldersCmd struct {
	cmdutil.YesFlag
}

func (c *CleanRecipeFoldersCmd) OperationIDs() []string {
	return []string{"clean_recipe_folders_api_admin_maintenance_clean_recipe_folders_post"}
}

func (c *CleanRecipeFoldersCmd) Run(env *cmdutil.Env) error {
	if err := c.Confirm("cleaning recipe folders"); err != nil {
		return err
	}
	return call(env, func(m *mealie.Client) (*http.Response, error) {
		return m.CleanRecipeFoldersApiAdminMaintenanceCleanRecipeFoldersPost(env.Ctx, nil)
	})
}

// CleanTempCmd is "mealie admin maintenance clean-temp --yes".
type CleanTempCmd struct {
	cmdutil.YesFlag
}

func (c *CleanTempCmd) OperationIDs() []string {
	return []string{"clean_temp_api_admin_maintenance_clean_temp_post"}
}

func (c *CleanTempCmd) Run(env *cmdutil.Env) error {
	if err := c.Confirm("cleaning temporary files"); err != nil {
		return err
	}
	return call(env, func(m *mealie.Client) (*http.Response, error) {
		return m.CleanTempApiAdminMaintenanceCleanTempPost(env.Ctx, nil)
	})
}

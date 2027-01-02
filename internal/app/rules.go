package app

// Anyone is for who has a key, whatever they can do. The answer has only what is
// theirs.
const Anyone Role = "anyone"

// Rule is who can do one thing of the API.
type Rule struct {
	// Least is the role that it needs: in the project that it is about or, when it
	// is about none, in all of them.
	Least Role
	// Reads is for a key that is read-only too.
	Reads bool
}

const (
	reads = true
	no    = false
)

// rules has every method of API, by its name. This is the only place that says
// who can do what: no door looks at the role. What depends on more than the role,
// like the tasks that an operator was given, is where the thing is done.
var rules = map[string]Rule{
	"Me":             {Anyone, reads},
	"Status":         {Admin, reads},
	"HomeSettings":   {Admin, reads},
	"SetHomeSetting": {Admin, no},
	"Changes":        {Anyone, reads}, // of the projects where they are an admin
	"Backup":         {Admin, no},
	"Restore":        {Admin, no},

	"HTTPS":       {Admin, reads},
	"SetHTTPS":    {Admin, no},
	"DeleteHTTPS": {Admin, no},
	"Company":     {Admin, reads},
	"SetCompany":  {Admin, no},

	"Projects":      {Anyone, reads}, // only the ones that they can see
	"CreateProject": {Admin, no},
	"DeleteProject": {Admin, no},
	"Settings":      {Viewer, reads},
	"SetSetting":    {Admin, no},

	"Hosts":        {Viewer, reads},
	"AddHost":      {Admin, no},
	"Identity":     {Admin, no},
	"HostIdentity": {Admin, reads},
	"TrustHost":    {Admin, no},
	"TryAccess":    {Admin, no},
	"Shell":        {Admin, no},

	"Tasks":     {Viewer, reads},
	"File":      {Viewer, reads},
	"SaveFile":  {Admin, no},
	"Lint":      {Viewer, reads},
	"Templates": {Viewer, reads},
	"Template":  {Viewer, reads},
	"Problems":  {Admin, no},
	"Complete":  {Admin, no},
	"Help":      {Admin, no},

	"Modules":         {Viewer, reads},
	"CommonModules":   {Anyone, reads}, // Modules and Templates without a project
	"CommonTemplates": {Anyone, reads},
	"OfficialModules": {Admin, no},
	"ModuleFrom":      {Admin, no},
	"DisableModule":   {Admin, no},
	"DeleteModule":    {Admin, no},

	"Plan":   {Operator, no},
	"Start":  {Operator, no},
	"Runs":   {Viewer, reads},
	"Run":    {Viewer, reads},
	"Cancel": {Operator, no},
	"Follow": {Viewer, reads},

	"Approvals":     {Viewer, reads},
	"Approval":      {Viewer, reads},
	"CheckApproval": {Admin, no},
	"Approve":       {Admin, no},
	"Refuse":        {Operator, no},

	"Schedules":      {Viewer, reads},
	"SaveSchedule":   {Admin, no},
	"DeleteSchedule": {Admin, no},

	"VaultStatus":     {Anyone, reads},
	"CreateVault":     {Admin, no},
	"OpenVault":       {Admin, no},
	"CloseVault":      {Admin, no},
	"ChangePassword":  {Admin, no},
	"SuggestPassword": {Admin, reads},

	"Secrets":      {Keeper, reads},
	"Secret":       {Keeper, reads},
	"SaveSecret":   {Keeper, no},
	"DeleteSecret": {Keeper, no},

	"Users":       {Admin, reads},
	"AddUser":     {Admin, no},
	"EditUser":    {Admin, no},
	"EditProfile": {Anyone, no}, // your own, or the one of others for an admin
	"Names":       {Anyone, reads},
	"Invite":      {Admin, no},
	"DeleteUser":  {Admin, no},
	"Keys":        {Anyone, reads},
	"AddKey":      {Anyone, no},
	"DeleteKey":   {Anyone, no},
}

// RuleOf is the one of a method of API. One without a rule stops the program:
// nobody would know who can use it.
func RuleOf(method string) Rule {
	r, ok := rules[method]
	if !ok {
		panic("app: " + method + " is not in rules.go")
	}
	return r
}

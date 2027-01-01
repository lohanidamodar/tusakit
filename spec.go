package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

var (
	dimensions   = []string{"2d", "3d", "2.5d"}
	cameras      = []string{"top-down", "side", "chase", "isometric", "portrait-lane"}
	targetNames  = []string{"windows", "linux", "macos", "android", "ios", "web"}
	renderers    = []string{"auto", "forward_plus", "mobile", "compatibility"}
	features     = brickNames()
	controllers  = []string{"none", "first-person", "third-person"}
	skillNames   = []string{"game-feel", "maximizing-game-feel", "game-ui-ux", "input-systems", "godot-ui-designer"}
	gameName     = regexp.MustCompile(`^[a-z][a-z0-9-]{0,62}$`)
	releaseTag   = regexp.MustCompile(`^4\.[0-9]+(?:\.[0-9]+)?-(?:stable|rc[1-9][0-9]*)$`)
	minorVersion = regexp.MustCompile(`^4\.[0-9]+`)
	deviceName   = regexp.MustCompile(`^(con|prn|aux|nul|com[1-9]|lpt[1-9])$`)
)

type spec struct {
	Tool        string   `yaml:"tusakit,omitempty"`
	Name        string   `yaml:"name"`
	Template    string   `yaml:"template"`
	Dimension   string   `yaml:"dimension"`
	Camera      string   `yaml:"camera"`
	Controller  string   `yaml:"controller"`
	Targets     []string `yaml:"targets"`
	Orientation string   `yaml:"orientation"`
	Renderer    string   `yaml:"renderer"`
	Version     string   `yaml:"godot_version"`
	Features    []string `yaml:"features"`
	Skills      []string `yaml:"skills"`
	MCPCommand  string   `yaml:"mcp_command,omitempty"`
	MCPArgs     []string `yaml:"mcp_args,omitempty"`
	Git         *bool    `yaml:"git"`
}

func contains(values []string, value string) bool { return slices.Contains(values, value) }
func (s spec) Has(feature string) bool            { return contains(s.Features, feature) }
func (s spec) Is2D() bool                         { return s.Dimension == "2d" }
func (s spec) Explore() bool                      { return s.Template == "explore" }
func (s spec) Survivors() bool                    { return s.Template == "survivors" }
func (s spec) Racer() bool                        { return s.Template == "racer" }

// OwnView says that the template has its own camera, display and rules.
func (s spec) OwnView() bool { return len(templateOf(s.Template).cameras) != 0 }

// Autoloads reports whether project.godot needs an autoload section.
func (s spec) Autoloads() bool {
	return slices.ContainsFunc(bricks, func(b brick) bool { return b.autoload && s.Has(b.name) })
}

// Servers lists the tools that the project offers to an AI, by name.
func (s spec) Servers() map[string]any {
	servers := map[string]any{}
	if s.MCPCommand != "" {
		godot := map[string]any{"command": s.MCPCommand}
		if len(s.MCPArgs) != 0 {
			godot["args"] = s.MCPArgs
		}
		servers["godot"] = godot
	}
	// Both sign in by themselves or need no account, so there is no key to keep.
	if s.Has("shilpa") {
		servers["shilpa-studio"] = map[string]any{"type": "http", "url": "https://shilpastudio.appwrite.network/mcp"}
	}
	if s.Has("wavatlas") {
		servers["wavatlas"] = map[string]any{"type": "http", "url": "https://wavatlas.appwrite.network/api/mcp"}
	}
	return servers
}
func (s spec) Shop() bool     { return s.Template == "shop" }
func (s spec) Starter() bool  { return s.Template == "starter" }
func (s spec) Playable() bool { return !s.Starter() || s.Has("sample") }

// WorldScene is the place that main.tscn holds, or "".
func (s spec) WorldScene() string {
	if scene := templateOf(s.Template).scene; scene != "" {
		return "res://" + scene
	}
	return ""
}

func (s spec) HasController() bool { return s.Controller != "" && s.Controller != "none" }
func (s spec) Portrait() bool      { return s.Orientation == "portrait" }
func (s spec) Minor() string       { return minorVersion.FindString(s.Version) }
func (s spec) NativeMobile() bool {
	return contains(s.Targets, "android") || contains(s.Targets, "ios")
}
func (s spec) DesktopRenderer() string { return s.renderers().desktop }
func (s spec) PhoneRenderer() string   { return s.renderers().phone }
func (s spec) WebRenderer() string     { return s.renderers().web }

type rendererSet struct {
	desktop, phone, web string
}

func (s spec) renderers() rendererSet {
	if s.Renderer != "auto" {
		return rendererSet{s.Renderer, s.Renderer, s.Renderer}
	}
	// Web and native projects share resources. A Compatibility base also works
	// on an editor used to develop a Web configuration.
	if s.Is2D() || contains(s.Targets, "web") {
		return rendererSet{"gl_compatibility", "gl_compatibility", "gl_compatibility"}
	}
	// Measured on a mid-range Android phone: the same frame rate as Mobile, and
	// about half the wait before the first picture.
	if contains(s.Targets, "android") {
		return rendererSet{"forward_plus", "gl_compatibility", "gl_compatibility"}
	}
	return rendererSet{"forward_plus", "mobile", "gl_compatibility"}
}

func (s spec) RendererLabel() string {
	return map[string]string{"forward_plus": "Forward Plus", "mobile": "Mobile", "gl_compatibility": "GL Compatibility"}[s.DesktopRenderer()]
}

func csv(value string) []string {
	if value == "" {
		return []string{}
	}
	items := strings.Split(value, ",")
	for i := range items {
		items[i] = strings.TrimSpace(items[i])
	}
	return items
}

func selection(values, allowed []string, kind string) ([]string, error) {
	if len(values) == 1 {
		switch values[0] {
		case "all":
			if kind != "targets" {
				return slices.Clone(allowed), nil
			}
		case "none":
			if kind != "targets" {
				return []string{}, nil
			}
		}
	}
	out := []string{}
	for _, value := range values {
		if value == "desktop" && kind == "targets" {
			out = append(out, "windows", "linux", "macos")
			continue
		}
		if !contains(allowed, value) {
			return nil, fmt.Errorf("invalid %s choice %q (choose from %s)", kind, value, strings.Join(allowed, ", "))
		}
		out = append(out, value)
	}
	ordered := []string{}
	for _, item := range allowed {
		if contains(out, item) {
			ordered = append(ordered, item)
		}
	}
	return ordered, nil
}

func readSpec(path string) (spec, error) {
	var cfg spec
	f, err := os.Open(path)
	if err != nil {
		return cfg, err
	}
	defer f.Close()
	decoder := yaml.NewDecoder(f)
	decoder.KnownFields(true)
	if err := decoder.Decode(&cfg); err != nil {
		return cfg, fmt.Errorf("read spec: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return cfg, errors.New("spec must contain exactly one YAML document")
	}
	return cfg, nil
}

func defaultFeatures(cfg spec) []string {
	all := []string{"menu", "pause", "settings", "controls", "comfort", "save", "audio", "feel", "hints", "loading", "gamepad", "locale", "shilpa", "wavatlas", "theme"}
	if cfg.Starter() {
		all = append(all, "sample")
	} else {
		all = append(all, "notes")
	}
	if hasMobileTarget(cfg.Targets) {
		all = append(all, "touch")
	}
	return all
}

func hasMobileTarget(targets []string) bool {
	return contains(targets, "android") || contains(targets, "ios")
}

func resolve(opts cliArgs, in *bufio.Reader, out io.Writer) (spec, error) {
	var cfg spec
	if path, ok := opts.values["spec"]; ok {
		var err error
		cfg, err = readSpec(path)
		if err != nil {
			return cfg, err
		}
	}
	if opts.name != "" {
		cfg.Name = opts.name
	}
	for key, field := range map[string]*string{
		"template": &cfg.Template, "dimension": &cfg.Dimension, "camera": &cfg.Camera, "orientation": &cfg.Orientation,
		"controller": &cfg.Controller,
		"renderer":   &cfg.Renderer, "godot-version": &cfg.Version, "mcp-command": &cfg.MCPCommand,
	} {
		if value, ok := opts.values[key]; ok {
			*field = value
		}
	}
	for key, field := range map[string]*[]string{"targets": &cfg.Targets, "features": &cfg.Features, "skills": &cfg.Skills} {
		if value, ok := opts.values[key]; ok {
			*field = csv(value)
		}
	}
	if opts.flags["no-git"] || cfg.Git == nil {
		git := !opts.flags["no-git"]
		cfg.Git = &git
	}

	p := promptReader{in: in, out: out, enabled: !opts.flags["yes"]}
	p.fill("Game slug", &cfg.Name, "", nil)
	p.fill("Template", &cfg.Template, "starter", templateNames())
	if own := templateOf(cfg.Template).controllers; own != nil {
		if cfg.Dimension == "" {
			cfg.Dimension = "3d"
		}
		p.fill("3D player controller", &cfg.Controller, own[0], own)
	}
	dimensionChoices := dimensions
	if cfg.OwnView() {
		dimensionChoices = []string{"3d", "2.5d"}
	}
	p.fill("Dimension", &cfg.Dimension, "3d", dimensionChoices)
	if cfg.Dimension == "3d" && !cfg.OwnView() {
		p.fill("3D player controller", &cfg.Controller, "none", controllers)
	}
	camera := "chase"
	cameraChoices := cameras
	if cfg.Is2D() {
		camera = "top-down"
		cameraChoices = []string{"top-down", "side", "isometric", "portrait-lane"}
	}
	if own := templateOf(cfg.Template).cameras; own != nil {
		cameraChoices = own
	}
	switch cfg.Controller {
	case "first-person":
		if cfg.Camera == "" {
			cfg.Camera = "first-person"
		}
	case "third-person":
		if cfg.Camera == "" {
			cfg.Camera = "chase"
		}
	default:
		p.fill("Camera", &cfg.Camera, camera, cameraChoices)
	}
	p.fillList("Targets", &cfg.Targets, []string{"desktop"}, append([]string{"desktop"}, targetNames...))
	orientation := "landscape"
	if cfg.Camera == "portrait-lane" {
		orientation = "portrait"
	}
	p.fill("Orientation", &cfg.Orientation, orientation, []string{"landscape", "portrait"})
	p.fill("Renderer", &cfg.Renderer, "auto", renderers)
	p.fill("Godot release tag", &cfg.Version, "4.8-stable", nil)
	p.fillList("Features", &cfg.Features, defaultFeatures(cfg), append([]string{"all", "none"}, features...))
	p.fillList("Skills", &cfg.Skills, []string{"all"}, append([]string{"all", "none"}, skillNames...))
	if p.err != nil {
		return cfg, p.err
	}
	return normalize(cfg)
}

type promptReader struct {
	in      *bufio.Reader
	out     io.Writer
	enabled bool
	err     error
}

func (p *promptReader) fill(label string, field *string, fallback string, choices []string) {
	if *field != "" || p.err != nil {
		return
	}
	*field = fallback
	if !p.enabled {
		return
	}
	fmt.Fprint(p.out, label)
	if len(choices) != 0 {
		fmt.Fprintf(p.out, " (%s)", strings.Join(choices, ", "))
	}
	if fallback != "" {
		fmt.Fprintf(p.out, " [%s]", fallback)
	}
	fmt.Fprint(p.out, ": ")
	line, err := p.in.ReadString('\n')
	if err != nil && !(errors.Is(err, io.EOF) && len(line) != 0) {
		p.err = fmt.Errorf("reading %s: %w", label, err)
		return
	}
	if answer := strings.TrimSpace(line); answer != "" {
		*field = answer
	}
}

func (p *promptReader) fillList(label string, field *[]string, fallback, choices []string) {
	if *field != nil {
		return
	}
	answer := ""
	p.fill(label, &answer, strings.Join(fallback, ","), choices)
	*field = csv(answer)
}

func normalize(cfg spec) (spec, error) {
	if !gameName.MatchString(cfg.Name) || deviceName.MatchString(cfg.Name) || strings.HasSuffix(cfg.Name, "-") {
		return cfg, errors.New("game name must be a portable lowercase slug, e.g. lantern-race")
	}
	if cfg.Template == "" {
		cfg.Template = "starter"
	}
	if !contains(templateNames(), cfg.Template) {
		return cfg, fmt.Errorf("unknown template %q (choose from %s)", cfg.Template, strings.Join(templateNames(), ", "))
	}
	if cfg.Controller == "" {
		cfg.Controller = "none"
	}
	if !contains(controllers, cfg.Controller) || cfg.HasController() && cfg.Dimension != "3d" {
		return cfg, errors.New("choose none, first-person, or third-person; player controllers require dimension 3d")
	}
	if cfg.Controller == "first-person" && cfg.Camera != "first-person" || cfg.Controller == "third-person" && cfg.Camera != "chase" {
		return cfg, errors.New("first-person requires the first-person camera; third-person requires the chase camera")
	}
	if !contains(dimensions, cfg.Dimension) || !contains(cameras, cfg.Camera) && cfg.Controller != "first-person" {
		return cfg, fmt.Errorf("invalid dimension/camera %q/%q", cfg.Dimension, cfg.Camera)
	}
	if cfg.Is2D() && cfg.Camera == "chase" {
		return cfg, errors.New("chase requires a 3D or 2.5D scene")
	}
	if cfg.Orientation != "landscape" && !cfg.Portrait() || cfg.Camera == "portrait-lane" && !cfg.Portrait() {
		return cfg, errors.New("choose landscape or portrait; portrait-lane requires portrait")
	}
	if !releaseTag.MatchString(cfg.Version) {
		return cfg, errors.New("supply an exact Godot 4 release tag, e.g. 4.8-stable or 4.8-rc3")
	}
	if !contains(renderers, cfg.Renderer) {
		return cfg, fmt.Errorf("invalid renderer %q", cfg.Renderer)
	}
	if cfg.Renderer == "compatibility" {
		cfg.Renderer = "gl_compatibility"
	}
	var err error
	cfg.Targets, err = selection(cfg.Targets, targetNames, "targets")
	if err != nil {
		return cfg, err
	}
	if len(cfg.Targets) == 0 {
		return cfg, errors.New("choose at least one export target")
	}
	if contains(cfg.Targets, "web") && cfg.WebRenderer() != "gl_compatibility" {
		return cfg, errors.New("Web requires auto or compatibility rendering")
	}
	if own := templateOf(cfg.Template).controllers; own != nil && !contains(own, cfg.Controller) {
		return cfg, fmt.Errorf("the %s template needs a %s controller", cfg.Template, strings.Join(own, " or "))
	}
	if own := templateOf(cfg.Template).cameras; own != nil && (cfg.Is2D() || cfg.HasController() || !contains(own, cfg.Camera)) {
		return cfg, fmt.Errorf("the %s template is 3D or 2.5D without a controller, and its camera is one of %s", cfg.Template, strings.Join(own, ", "))
	}
	if cfg.Features, err = resolveBricks(cfg); err != nil {
		return cfg, err
	}
	if cfg.Skills, err = selection(cfg.Skills, skillNames, "skills"); err != nil {
		return cfg, err
	}
	if len(cfg.MCPArgs) != 0 && cfg.MCPCommand == "" {
		return cfg, errors.New("mcp_args requires mcp_command")
	}
	return cfg, nil
}

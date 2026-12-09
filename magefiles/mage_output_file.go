//go:build ignore
// +build ignore

package main

import (
	_context "context"
	_flag "flag"
	_fmt "fmt"
	_io "io"
	_log "log"
	_os "os"
	_signal "os/signal"
	_filepath "path/filepath"
	_sort "sort"
	_strconv "strconv"
	_strings "strings"
	_syscall "syscall"
	_tabwriter "text/tabwriter"
	_time "time"
	
)

func main() {
	// Use local types and functions in order to avoid name conflicts with additional magefiles.
	type arguments struct {
		Verbose       bool          // print out log statements
		List          bool          // print out a list of targets
		Help          bool          // print out help for a specific target
		Timeout       _time.Duration // set a timeout to running the targets
		Args          []string      // args contain the non-flag command-line arguments
	}

	parseBool := func(env string) bool {
		val := _os.Getenv(env)
		if val == "" {
			return false
		}		
		b, err := _strconv.ParseBool(val)
		if err != nil {
			_log.Printf("warning: environment variable %s is not a valid bool value: %v", env, val)
			return false
		}
		return b
	}

	parseDuration := func(env string) _time.Duration {
		val := _os.Getenv(env)
		if val == "" {
			return 0
		}		
		d, err := _time.ParseDuration(val)
		if err != nil {
			_log.Printf("warning: environment variable %s is not a valid duration value: %v", env, val)
			return 0
		}
		return d
	}
	args := arguments{}
	fs := _flag.FlagSet{}
	fs.SetOutput(_os.Stdout)

	// default flag set with ExitOnError and auto generated PrintDefaults should be sufficient
	fs.BoolVar(&args.Verbose, "v", parseBool("MAGEFILE_VERBOSE"), "show verbose output when running targets")
	fs.BoolVar(&args.List, "l", parseBool("MAGEFILE_LIST"), "list targets for this binary")
	fs.BoolVar(&args.Help, "h", parseBool("MAGEFILE_HELP"), "print out help for a specific target")
	fs.DurationVar(&args.Timeout, "t", parseDuration("MAGEFILE_TIMEOUT"), "timeout in duration parsable format (e.g. 5m30s)")
	fs.Usage = func() {
		_fmt.Fprintf(_os.Stdout, `
%s [options] [target]

Commands:
  -l    list targets in this binary
  -h    show this help

Options:
  -h    show description of a target
  -t <string>
        timeout in duration parsable format (e.g. 5m30s)
  -v    show verbose output when running targets
 `[1:], _filepath.Base(_os.Args[0]))
	}
	if err := fs.Parse(_os.Args[1:]); err != nil {
		// flag will have printed out an error already.
		return
	}
	args.Args = fs.Args()
	if args.Help && len(args.Args) == 0 {
		fs.Usage()
		return
	}
		
	var printName = func(str string) string {
	// color is ANSI color type
	type color int

	// If you add/change/remove any items in this constant,
	// you will need to run "stringer -type=color" in this directory again.
	// NOTE: Please keep the list in an alphabetical order.
	const (
		black color = iota
		red
		green
		yellow
		blue
		magenta
		cyan
		white
		brightblack
		brightred
		brightgreen
		brightyellow
		brightblue
		brightmagenta
		brightcyan
		brightwhite
	)

	// AnsiColor are ANSI color codes for supported terminal colors.
	var ansiColor = map[color]string{
		black:         "\u001b[30m",
		red:           "\u001b[31m",
		green:         "\u001b[32m",
		yellow:        "\u001b[33m",
		blue:          "\u001b[34m",
		magenta:       "\u001b[35m",
		cyan:          "\u001b[36m",
		white:         "\u001b[37m",
		brightblack:   "\u001b[30;1m",
		brightred:     "\u001b[31;1m",
		brightgreen:   "\u001b[32;1m",
		brightyellow:  "\u001b[33;1m",
		brightblue:    "\u001b[34;1m",
		brightmagenta: "\u001b[35;1m",
		brightcyan:    "\u001b[36;1m",
		brightwhite:   "\u001b[37;1m",
	}

	const colorName = "blackredgreenyellowbluemagentacyanwhitebrightblackbrightredbrightgreenbrightyellowbrightbluebrightmagentabrightcyanbrightwhite"

	var colorIndex = [...]uint8{0, 5, 8, 13, 19, 23, 30, 34, 39, 50, 59, 70, 82, 92, 105, 115, 126}

	colorToLowerString := func(i color) string {
		if i < 0 || i >= color(len(colorIndex)-1) {
			return "color(" + _strconv.FormatInt(int64(i), 10) + ")"
		}
		return colorName[colorIndex[i]:colorIndex[i+1]]
	}

	// ansiColorReset is an ANSI color code to reset the terminal color.
	const ansiColorReset = "\033[0m"

	// defaultTargetAnsiColor is a default ANSI color for colorizing targets.
	// It is set to Cyan as an arbitrary color, because it has a neutral meaning
	var defaultTargetAnsiColor = ansiColor[cyan]

	getAnsiColor := func(color string) (string, bool) {
		colorLower := _strings.ToLower(color)
		for k, v := range ansiColor {
			colorConstLower := colorToLowerString(k)
			if colorConstLower == colorLower {
				return v, true
			}
		}
		return "", false
	}

	// Terminals which  don't support color:
	//
	//	TERM=vt100
	//	TERM=cygwin
	//	TERM=xterm-mono
	var noColorTerms = map[string]bool{
		"vt100":      false,
		"cygwin":     false,
		"xterm-mono": false,
	}

	// terminalSupportsColor checks if the current console supports color output
	//
	// Supported:
	//
	//	linux, mac, or windows's ConEmu, Cmder, putty, git-bash.exe, pwsh.exe
	//
	// Not supported:
	//
	//	windows cmd.exe, powerShell.exe
	terminalSupportsColor := func() bool {
		envTerm := _os.Getenv("TERM")
		if _, ok := noColorTerms[envTerm]; ok {
			return false
		}
		return true
	}

	// enableColor reports whether the user has requested to enable a color output.
	enableColor := func() bool {
		b, _ := _strconv.ParseBool(_os.Getenv("MAGEFILE_ENABLE_COLOR"))
		return b
	}

	// targetColor returns the ANSI color which should be used to colorize targets.
	targetColor := func() string {
		s, exists := _os.LookupEnv("MAGEFILE_TARGET_COLOR")
		if exists {
			if c, ok := getAnsiColor(s); ok {
				return c
			}
		}
		return defaultTargetAnsiColor
	}

	// store the color terminal variables, so that the detection isn't repeated for each target
	var enableColorValue = enableColor() && terminalSupportsColor()
	var targetColorValue = targetColor()

	if enableColorValue {
		return _fmt.Sprintf("%s%s%s", targetColorValue, str, ansiColorReset)
	}

	return str
}


	list := func() error {
		
		targets := map[string]string{
			"build:allBins": "builds the binaries for all components.",
			"build:allBinsDev": "builds the development binaries for all components.",
			"build:allBinsRelease": "builds the release binaries for all components.",
			"build:allImages": "builds and pushes images for all components.",
			"build:allImagesDev": "builds and pushes development images for all components.",
			"build:apiBin": "builds the REST API binary.",
			"build:apiBinDev": "builds the REST API binary for the architcture of the machine where it is built.",
			"build:apiBinRelease": "builds the REST API binary for release architecture.",
			"build:apiImage": "builds and pushes a REST API container image.",
			"build:apiImageDev": "builds and pushes a development REST API container image.",
			"build:apiImageRelease": "builds and pushes a release REST API container image.",
			"build:dbMigratorBin": "builds the database migrator binary.",
			"build:dbMigratorBinDev": "builds the database migrator binary for the architcture of the machine where it is built.",
			"build:dbMigratorBinRelease": "builds the database migrator binary for release architecture.",
			"build:dbMigratorImage": "builds and pushes a database migrator container image.",
			"build:dbMigratorImageDev": "builds and pushes a development database migrator container image.",
			"build:dbMigratorImageRelease": "builds and pushes a release database migrator container image.",
			"build:djangoControllerBin": "builds the django-controller binary.",
			"build:djangoControllerBinDev": "builds the django-controller binary for the architcture of the machine where it is built.",
			"build:djangoControllerBinRelease": "builds the django-controller binary for release architecture.",
			"build:djangoControllerImage": "builds and pushes a django-controller container image.",
			"build:djangoControllerImageDev": "builds and pushes a development django-controller container image.",
			"build:djangoControllerImageRelease": "builds and pushes a release django-controller container image.",
			"build:plugin": "compiles the extension's tptctl plugin.",
			"build:pluginImage": "builds and pushes a plugin container image.",
			"build:pluginImageDev": "builds and pushes a development plugin container image.",
			"build:pluginImageRelease": "builds and pushes a release plugin container image.",
			"build:tptctlBin": "builds the plugin binary.",
			"build:tptctlBinDev": "builds the plugin binary for the architcture of the machine where it is built.",
			"build:tptctlBinRelease": "builds the plugin binary for release architecture.",
			"dev:generateSwaggerDocs": "generates the API server swagger documentation served by the API.",
			"dev:loadImage": "builds and loads an image to the provided kind cluster.",
			"dev:localRegistryDown": "stops and removes the local container registry.",
			"dev:localRegistryUp": "starts a docker container to serve as a local container registry.",
			"install:plugin": "builds the tptctl plugin and installs it in the tptctl plugin directory.",
			"package:allManifests": "stitches multi-arch manifest lists for every component in parallel, sourced from the installer's authoritative controller list so adding a new controller automatically extends coverage.",
			"package:manifest": "stitches per-arch images into a multi-arch manifest list under the canonical tag.",
			"test:race": "runs go test -race on packages that contain *_race_test.go files.",
			"test:unit": "runs the unit tests across the threeport packages.",
		}

		keys := make([]string, 0, len(targets))
		for name := range targets {
			keys = append(keys, name)
		}
		_sort.Strings(keys)

		_fmt.Println("Targets:")
		w := _tabwriter.NewWriter(_os.Stdout, 0, 4, 4, ' ', 0)
		for _, name := range keys {
			_fmt.Fprintf(w, "  %v\t%v\n", printName(name), targets[name])
		}
		err := w.Flush()
		return err
	}

	var ctx _context.Context
	ctxCancel := func(){}

	// by deferring in a closure, we let the cancel function get replaced
	// by the getContext function.
	defer func() {
		ctxCancel()
	}()

	getContext := func() (_context.Context, func()) {
		if ctx == nil {
			if args.Timeout != 0 {
				ctx, ctxCancel = _context.WithTimeout(_context.Background(), args.Timeout)
			} else {
				ctx, ctxCancel = _context.WithCancel(_context.Background())
			}
		}

		return ctx, ctxCancel
	}

	runTarget := func(logger *_log.Logger, fn func(_context.Context) error) interface{} {
		var err interface{}
		ctx, cancel := getContext()
		d := make(chan interface{})
		go func() {
			defer func() {
				err := recover()
				d <- err
			}()
			err := fn(ctx)
			d <- err
		}()
		sigCh := make(chan _os.Signal, 1)
		_signal.Notify(sigCh, _syscall.SIGINT)
		select {
		case <-sigCh:
			logger.Println("cancelling mage targets, waiting up to 5 seconds for cleanup...")
			cancel()
			cleanupCh := _time.After(5 * _time.Second)

			select {
			// target exited by itself
			case err = <-d:
				return err
			// cleanup timeout exceeded
			case <-cleanupCh:
				return _fmt.Errorf("cleanup timeout exceeded")
			// second SIGINT received
			case <-sigCh:
				logger.Println("exiting mage")
				return _fmt.Errorf("exit forced")
			}
		case <-ctx.Done():
			cancel()
			e := ctx.Err()
			_fmt.Printf("ctx err: %v\n", e)
			return e
		case err = <-d:
			// we intentionally don't cancel the context here, because
			// the next target will need to run with the same _context.
			return err
		}
	}
	// This is necessary in case there aren't any targets, to avoid an unused
	// variable error.
	_ = runTarget

	handleError := func(logger *_log.Logger, err interface{}) {
		if err != nil {
			logger.Printf("Error: %+v\n", err)
			type code interface {
				ExitStatus() int
			}
			if c, ok := err.(code); ok {
				_os.Exit(c.ExitStatus())
			}
			_os.Exit(1)
		}
	}
	_ = handleError

	// Set MAGEFILE_VERBOSE so mg.Verbose() reflects the flag value.
	if args.Verbose {
		_os.Setenv("MAGEFILE_VERBOSE", "1")
	} else {
		_os.Setenv("MAGEFILE_VERBOSE", "0")
	}

	_log.SetFlags(0)
	if !args.Verbose {
		_log.SetOutput(_io.Discard)
	}
	logger := _log.New(_os.Stderr, "", 0)
	if args.List {
		if err := list(); err != nil {
			_log.Println(err)
			_os.Exit(1)
		}
		return
	}

	if args.Help {
		if len(args.Args) < 1 {
			logger.Println("no target specified")
			_os.Exit(2)
		}
		switch _strings.ToLower(args.Args[0]) {
			case "build:allbins":
				_fmt.Println("AllBins builds the binaries for all components.")
				_fmt.Println()
				
				_fmt.Print("Usage:\n\n\tmagebin build:allbins <arch>\n\n")
				var aliases []string
				if len(aliases) > 0 {
					_sort.Strings(aliases)
					_fmt.Printf("Aliases: %s\n\n", _strings.Join(aliases, ", "))
				}
				return
			case "build:allbinsdev":
				_fmt.Println("AllBinsDev builds the development binaries for all components.")
				_fmt.Println()
				
				_fmt.Print("Usage:\n\n\tmagebin build:allbinsdev\n\n")
				var aliases []string
				if len(aliases) > 0 {
					_sort.Strings(aliases)
					_fmt.Printf("Aliases: %s\n\n", _strings.Join(aliases, ", "))
				}
				return
			case "build:allbinsrelease":
				_fmt.Println("AllBinsRelease builds the release binaries for all components.")
				_fmt.Println()
				
				_fmt.Print("Usage:\n\n\tmagebin build:allbinsrelease\n\n")
				var aliases []string
				if len(aliases) > 0 {
					_sort.Strings(aliases)
					_fmt.Printf("Aliases: %s\n\n", _strings.Join(aliases, ", "))
				}
				return
			case "build:allimages":
				_fmt.Println("AllImages builds and pushes images for all components. Pre-compiles binaries for every requested arch in parallel, then packages each component image in parallel. A multi-arch arch value (e.g. amd64,arm64) produces a multi-arch manifest in one push. A single arch (e.g. amd64) pushes only that arch under the given tag; use package:allManifests to stitch single-arch tags from separate runs into a multi-arch manifest list. Set PARALLEL_IMAGE_BUILD >= 1 to cap packaging concurrency (e.g. 'PARALLEL_IMAGE_BUILD=4 mage build:allImages ghcr.io/foo v1 amd64,arm64'). Set IMAGES to a comma-separated list of component binary names to build only those (e.g. IMAGES=rest-api,database-migrator mage build:allImages ...). All components build when IMAGES is unset, and a name that matches no component is an error. package:allManifests ignores IMAGES, so run it only after an unfiltered build.")
				_fmt.Println()
				
				_fmt.Print("Usage:\n\n\tmagebin build:allimages <imageRepo> <imageTag> <arch>\n\n")
				var aliases []string
				if len(aliases) > 0 {
					_sort.Strings(aliases)
					_fmt.Printf("Aliases: %s\n\n", _strings.Join(aliases, ", "))
				}
				return
			case "build:allimagesdev":
				_fmt.Println("AllImagesDev builds and pushes development images for all components. Set PARALLEL_IMAGE_BUILD >= 1 to control worker concurrency (e.g. 'PARALLEL_IMAGE_BUILD=4 mage build:allImagesDev').")
				_fmt.Println()
				
				_fmt.Print("Usage:\n\n\tmagebin build:allimagesdev\n\n")
				var aliases []string
				if len(aliases) > 0 {
					_sort.Strings(aliases)
					_fmt.Printf("Aliases: %s\n\n", _strings.Join(aliases, ", "))
				}
				return
			case "build:apibin":
				_fmt.Println("ApiBin builds the REST API binary.")
				_fmt.Println()
				
				_fmt.Print("Usage:\n\n\tmagebin build:apibin <arch>\n\n")
				var aliases []string
				if len(aliases) > 0 {
					_sort.Strings(aliases)
					_fmt.Printf("Aliases: %s\n\n", _strings.Join(aliases, ", "))
				}
				return
			case "build:apibindev":
				_fmt.Println("ApiBinDev builds the REST API binary for the architcture of the machine where it is built.")
				_fmt.Println()
				
				_fmt.Print("Usage:\n\n\tmagebin build:apibindev\n\n")
				var aliases []string
				if len(aliases) > 0 {
					_sort.Strings(aliases)
					_fmt.Printf("Aliases: %s\n\n", _strings.Join(aliases, ", "))
				}
				return
			case "build:apibinrelease":
				_fmt.Println("ApiBinRelease builds the REST API binary for release architecture.")
				_fmt.Println()
				
				_fmt.Print("Usage:\n\n\tmagebin build:apibinrelease\n\n")
				var aliases []string
				if len(aliases) > 0 {
					_sort.Strings(aliases)
					_fmt.Printf("Aliases: %s\n\n", _strings.Join(aliases, ", "))
				}
				return
			case "build:apiimage":
				_fmt.Println("ApiImage builds and pushes a REST API container image.")
				_fmt.Println()
				
				_fmt.Print("Usage:\n\n\tmagebin build:apiimage <imageRepo> <imageTag> <arch>\n\n")
				var aliases []string
				if len(aliases) > 0 {
					_sort.Strings(aliases)
					_fmt.Printf("Aliases: %s\n\n", _strings.Join(aliases, ", "))
				}
				return
			case "build:apiimagedev":
				_fmt.Println("ApiImageDev builds and pushes a development REST API container image.")
				_fmt.Println()
				
				_fmt.Print("Usage:\n\n\tmagebin build:apiimagedev\n\n")
				var aliases []string
				if len(aliases) > 0 {
					_sort.Strings(aliases)
					_fmt.Printf("Aliases: %s\n\n", _strings.Join(aliases, ", "))
				}
				return
			case "build:apiimagerelease":
				_fmt.Println("ApiImageRelease builds and pushes a release REST API container image.")
				_fmt.Println()
				
				_fmt.Print("Usage:\n\n\tmagebin build:apiimagerelease\n\n")
				var aliases []string
				if len(aliases) > 0 {
					_sort.Strings(aliases)
					_fmt.Printf("Aliases: %s\n\n", _strings.Join(aliases, ", "))
				}
				return
			case "build:dbmigratorbin":
				_fmt.Println("DbMigratorBin builds the database migrator binary.")
				_fmt.Println()
				
				_fmt.Print("Usage:\n\n\tmagebin build:dbmigratorbin <arch>\n\n")
				var aliases []string
				if len(aliases) > 0 {
					_sort.Strings(aliases)
					_fmt.Printf("Aliases: %s\n\n", _strings.Join(aliases, ", "))
				}
				return
			case "build:dbmigratorbindev":
				_fmt.Println("DbMigratorBinDev builds the database migrator binary for the architcture of the machine where it is built.")
				_fmt.Println()
				
				_fmt.Print("Usage:\n\n\tmagebin build:dbmigratorbindev\n\n")
				var aliases []string
				if len(aliases) > 0 {
					_sort.Strings(aliases)
					_fmt.Printf("Aliases: %s\n\n", _strings.Join(aliases, ", "))
				}
				return
			case "build:dbmigratorbinrelease":
				_fmt.Println("DbMigratorBinRelease builds the database migrator binary for release architecture.")
				_fmt.Println()
				
				_fmt.Print("Usage:\n\n\tmagebin build:dbmigratorbinrelease\n\n")
				var aliases []string
				if len(aliases) > 0 {
					_sort.Strings(aliases)
					_fmt.Printf("Aliases: %s\n\n", _strings.Join(aliases, ", "))
				}
				return
			case "build:dbmigratorimage":
				_fmt.Println("DbMigratorImage builds and pushes a database migrator container image.")
				_fmt.Println()
				
				_fmt.Print("Usage:\n\n\tmagebin build:dbmigratorimage <imageRepo> <imageTag> <arch>\n\n")
				var aliases []string
				if len(aliases) > 0 {
					_sort.Strings(aliases)
					_fmt.Printf("Aliases: %s\n\n", _strings.Join(aliases, ", "))
				}
				return
			case "build:dbmigratorimagedev":
				_fmt.Println("DbMigratorImageDev builds and pushes a development database migrator container image.")
				_fmt.Println()
				
				_fmt.Print("Usage:\n\n\tmagebin build:dbmigratorimagedev\n\n")
				var aliases []string
				if len(aliases) > 0 {
					_sort.Strings(aliases)
					_fmt.Printf("Aliases: %s\n\n", _strings.Join(aliases, ", "))
				}
				return
			case "build:dbmigratorimagerelease":
				_fmt.Println("DbMigratorImageRelease builds and pushes a release database migrator container image.")
				_fmt.Println()
				
				_fmt.Print("Usage:\n\n\tmagebin build:dbmigratorimagerelease\n\n")
				var aliases []string
				if len(aliases) > 0 {
					_sort.Strings(aliases)
					_fmt.Printf("Aliases: %s\n\n", _strings.Join(aliases, ", "))
				}
				return
			case "build:djangocontrollerbin":
				_fmt.Println("DjangoControllerBin builds the django-controller binary.")
				_fmt.Println()
				
				_fmt.Print("Usage:\n\n\tmagebin build:djangocontrollerbin <arch>\n\n")
				var aliases []string
				if len(aliases) > 0 {
					_sort.Strings(aliases)
					_fmt.Printf("Aliases: %s\n\n", _strings.Join(aliases, ", "))
				}
				return
			case "build:djangocontrollerbindev":
				_fmt.Println("DjangoControllerBinDev builds the django-controller binary for the architcture of the machine where it is built.")
				_fmt.Println()
				
				_fmt.Print("Usage:\n\n\tmagebin build:djangocontrollerbindev\n\n")
				var aliases []string
				if len(aliases) > 0 {
					_sort.Strings(aliases)
					_fmt.Printf("Aliases: %s\n\n", _strings.Join(aliases, ", "))
				}
				return
			case "build:djangocontrollerbinrelease":
				_fmt.Println("DjangoControllerBinRelease builds the django-controller binary for release architecture.")
				_fmt.Println()
				
				_fmt.Print("Usage:\n\n\tmagebin build:djangocontrollerbinrelease\n\n")
				var aliases []string
				if len(aliases) > 0 {
					_sort.Strings(aliases)
					_fmt.Printf("Aliases: %s\n\n", _strings.Join(aliases, ", "))
				}
				return
			case "build:djangocontrollerimage":
				_fmt.Println("DjangoControllerImage builds and pushes a django-controller container image.")
				_fmt.Println()
				
				_fmt.Print("Usage:\n\n\tmagebin build:djangocontrollerimage <imageRepo> <imageTag> <arch>\n\n")
				var aliases []string
				if len(aliases) > 0 {
					_sort.Strings(aliases)
					_fmt.Printf("Aliases: %s\n\n", _strings.Join(aliases, ", "))
				}
				return
			case "build:djangocontrollerimagedev":
				_fmt.Println("DjangoControllerImageDev builds and pushes a development django-controller container image.")
				_fmt.Println()
				
				_fmt.Print("Usage:\n\n\tmagebin build:djangocontrollerimagedev\n\n")
				var aliases []string
				if len(aliases) > 0 {
					_sort.Strings(aliases)
					_fmt.Printf("Aliases: %s\n\n", _strings.Join(aliases, ", "))
				}
				return
			case "build:djangocontrollerimagerelease":
				_fmt.Println("DjangoControllerImageRelease builds and pushes a release django-controller container image.")
				_fmt.Println()
				
				_fmt.Print("Usage:\n\n\tmagebin build:djangocontrollerimagerelease\n\n")
				var aliases []string
				if len(aliases) > 0 {
					_sort.Strings(aliases)
					_fmt.Printf("Aliases: %s\n\n", _strings.Join(aliases, ", "))
				}
				return
			case "build:plugin":
				_fmt.Println("Plugin compiles the extension's tptctl plugin.")
				_fmt.Println()
				
				_fmt.Print("Usage:\n\n\tmagebin build:plugin\n\n")
				var aliases []string
				if len(aliases) > 0 {
					_sort.Strings(aliases)
					_fmt.Printf("Aliases: %s\n\n", _strings.Join(aliases, ", "))
				}
				return
			case "build:pluginimage":
				_fmt.Println("PluginImage builds and pushes a plugin container image.")
				_fmt.Println()
				
				_fmt.Print("Usage:\n\n\tmagebin build:pluginimage <imageRepo> <imageTag> <arch>\n\n")
				var aliases []string
				if len(aliases) > 0 {
					_sort.Strings(aliases)
					_fmt.Printf("Aliases: %s\n\n", _strings.Join(aliases, ", "))
				}
				return
			case "build:pluginimagedev":
				_fmt.Println("PluginImageDev builds and pushes a development plugin container image.")
				_fmt.Println()
				
				_fmt.Print("Usage:\n\n\tmagebin build:pluginimagedev\n\n")
				var aliases []string
				if len(aliases) > 0 {
					_sort.Strings(aliases)
					_fmt.Printf("Aliases: %s\n\n", _strings.Join(aliases, ", "))
				}
				return
			case "build:pluginimagerelease":
				_fmt.Println("PluginImageRelease builds and pushes a release plugin container image.")
				_fmt.Println()
				
				_fmt.Print("Usage:\n\n\tmagebin build:pluginimagerelease\n\n")
				var aliases []string
				if len(aliases) > 0 {
					_sort.Strings(aliases)
					_fmt.Printf("Aliases: %s\n\n", _strings.Join(aliases, ", "))
				}
				return
			case "build:tptctlbin":
				_fmt.Println("TptctlBin builds the plugin binary.")
				_fmt.Println()
				
				_fmt.Print("Usage:\n\n\tmagebin build:tptctlbin <arch>\n\n")
				var aliases []string
				if len(aliases) > 0 {
					_sort.Strings(aliases)
					_fmt.Printf("Aliases: %s\n\n", _strings.Join(aliases, ", "))
				}
				return
			case "build:tptctlbindev":
				_fmt.Println("TptctlBinDev builds the plugin binary for the architcture of the machine where it is built.")
				_fmt.Println()
				
				_fmt.Print("Usage:\n\n\tmagebin build:tptctlbindev\n\n")
				var aliases []string
				if len(aliases) > 0 {
					_sort.Strings(aliases)
					_fmt.Printf("Aliases: %s\n\n", _strings.Join(aliases, ", "))
				}
				return
			case "build:tptctlbinrelease":
				_fmt.Println("TptctlBinRelease builds the plugin binary for release architecture.")
				_fmt.Println()
				
				_fmt.Print("Usage:\n\n\tmagebin build:tptctlbinrelease\n\n")
				var aliases []string
				if len(aliases) > 0 {
					_sort.Strings(aliases)
					_fmt.Printf("Aliases: %s\n\n", _strings.Join(aliases, ", "))
				}
				return
			case "dev:generateswaggerdocs":
				_fmt.Println("GenerateSwaggerDocs generates the API server swagger documentation served by the API.  It runs swag through 'go tool', so the version is the one this module's go.mod pins rather than whichever swag is on the PATH, and the docs come out the same on every machine.")
				_fmt.Println()
				
				_fmt.Print("Usage:\n\n\tmagebin dev:generateswaggerdocs\n\n")
				var aliases []string
				if len(aliases) > 0 {
					_sort.Strings(aliases)
					_fmt.Printf("Aliases: %s\n\n", _strings.Join(aliases, ", "))
				}
				return
			case "dev:loadimage":
				_fmt.Println("LoadImage builds and loads an image to the provided kind cluster.")
				_fmt.Println()
				
				_fmt.Print("Usage:\n\n\tmagebin dev:loadimage <kindClusterName> <component>\n\n")
				var aliases []string
				if len(aliases) > 0 {
					_sort.Strings(aliases)
					_fmt.Printf("Aliases: %s\n\n", _strings.Join(aliases, ", "))
				}
				return
			case "dev:localregistrydown":
				_fmt.Println("LocalRegistryDown stops and removes the local container registry.")
				_fmt.Println()
				
				_fmt.Print("Usage:\n\n\tmagebin dev:localregistrydown\n\n")
				var aliases []string
				if len(aliases) > 0 {
					_sort.Strings(aliases)
					_fmt.Printf("Aliases: %s\n\n", _strings.Join(aliases, ", "))
				}
				return
			case "dev:localregistryup":
				_fmt.Println("LocalRegistryUp starts a docker container to serve as a local container registry.")
				_fmt.Println()
				
				_fmt.Print("Usage:\n\n\tmagebin dev:localregistryup\n\n")
				var aliases []string
				if len(aliases) > 0 {
					_sort.Strings(aliases)
					_fmt.Printf("Aliases: %s\n\n", _strings.Join(aliases, ", "))
				}
				return
			case "install:plugin":
				_fmt.Println("Plugin builds the tptctl plugin and installs it in the tptctl plugin directory.")
				_fmt.Println()
				
				_fmt.Print("Usage:\n\n\tmagebin install:plugin\n\n")
				var aliases []string
				if len(aliases) > 0 {
					_sort.Strings(aliases)
					_fmt.Printf("Aliases: %s\n\n", _strings.Join(aliases, ", "))
				}
				return
			case "package:allmanifests":
				_fmt.Println("AllManifests stitches multi-arch manifest lists for every component in parallel, sourced from the installer's authoritative controller list so adding a new controller automatically extends coverage. Set PARALLEL_IMAGE_BUILD >= 1 to control worker concurrency (e.g. 'PARALLEL_IMAGE_BUILD=4 mage package:allManifests ghcr.io/foo v1 amd64,arm64').")
				_fmt.Println()
				
				_fmt.Print("Usage:\n\n\tmagebin package:allmanifests <imageRepo> <imageTag> <arches>\n\n")
				var aliases []string
				if len(aliases) > 0 {
					_sort.Strings(aliases)
					_fmt.Printf("Aliases: %s\n\n", _strings.Join(aliases, ", "))
				}
				return
			case "package:manifest":
				_fmt.Println("Manifest stitches per-arch images into a multi-arch manifest list under the canonical tag. Sources are looked up at <repo>/<image>:<tag>-<arch> for each arch in the comma-separated arches list and combined into <repo>/<image>:<tag> via 'docker buildx imagetools create'.")
				_fmt.Println()
				
				_fmt.Print("Usage:\n\n\tmagebin package:manifest <imageRepo> <imageName> <imageTag> <arches>\n\n")
				var aliases []string
				if len(aliases) > 0 {
					_sort.Strings(aliases)
					_fmt.Printf("Aliases: %s\n\n", _strings.Join(aliases, ", "))
				}
				return
			case "test:race":
				_fmt.Println("Race runs go test -race on packages that contain *_race_test.go files.")
				_fmt.Println()
				
				_fmt.Print("Usage:\n\n\tmagebin test:race\n\n")
				var aliases []string
				if len(aliases) > 0 {
					_sort.Strings(aliases)
					_fmt.Printf("Aliases: %s\n\n", _strings.Join(aliases, ", "))
				}
				return
			case "test:unit":
				_fmt.Println("Unit runs the unit tests across the threeport packages.")
				_fmt.Println()
				
				_fmt.Print("Usage:\n\n\tmagebin test:unit\n\n")
				var aliases []string
				if len(aliases) > 0 {
					_sort.Strings(aliases)
					_fmt.Printf("Aliases: %s\n\n", _strings.Join(aliases, ", "))
				}
				return
			default:
				logger.Printf("Unknown target: %q\n", args.Args[0])
				_os.Exit(2)
		}
	}
	if len(args.Args) < 1 {
		if err := list(); err != nil {
			logger.Println("Error:", err)
			_os.Exit(1)
		}
		return
	}
	for x := 0; x < len(args.Args); {
		target := args.Args[x]
		x++

		// resolve aliases
		switch _strings.ToLower(target) {
		
		}

		switch _strings.ToLower(target) {
		
			case "build:allbins":
				expected := x + 1
				if expected > len(args.Args) {
					// note that expected and args at this point include the arg for the target itself
					// so we subtract 1 here to show the number of args without the target.
					logger.Printf("not enough arguments for target \"Build:AllBins\", expected %v, got %v\n", expected-1, len(args.Args)-1)
					_os.Exit(2)
				}
				if args.Verbose {
					logger.Println("Running target:", "Build:AllBins")
				}
				
			arg0 := args.Args[x]
			x++
				wrapFn := func(ctx _context.Context) error {
					return Build{}.AllBins(arg0)
				}
				ret := runTarget(logger, wrapFn)
				handleError(logger, ret)
			case "build:allbinsdev":
				expected := x + 0
				if expected > len(args.Args) {
					// note that expected and args at this point include the arg for the target itself
					// so we subtract 1 here to show the number of args without the target.
					logger.Printf("not enough arguments for target \"Build:AllBinsDev\", expected %v, got %v\n", expected-1, len(args.Args)-1)
					_os.Exit(2)
				}
				if args.Verbose {
					logger.Println("Running target:", "Build:AllBinsDev")
				}
				
				wrapFn := func(ctx _context.Context) error {
					return Build{}.AllBinsDev()
				}
				ret := runTarget(logger, wrapFn)
				handleError(logger, ret)
			case "build:allbinsrelease":
				expected := x + 0
				if expected > len(args.Args) {
					// note that expected and args at this point include the arg for the target itself
					// so we subtract 1 here to show the number of args without the target.
					logger.Printf("not enough arguments for target \"Build:AllBinsRelease\", expected %v, got %v\n", expected-1, len(args.Args)-1)
					_os.Exit(2)
				}
				if args.Verbose {
					logger.Println("Running target:", "Build:AllBinsRelease")
				}
				
				wrapFn := func(ctx _context.Context) error {
					return Build{}.AllBinsRelease()
				}
				ret := runTarget(logger, wrapFn)
				handleError(logger, ret)
			case "build:allimages":
				expected := x + 3
				if expected > len(args.Args) {
					// note that expected and args at this point include the arg for the target itself
					// so we subtract 1 here to show the number of args without the target.
					logger.Printf("not enough arguments for target \"Build:AllImages\", expected %v, got %v\n", expected-1, len(args.Args)-1)
					_os.Exit(2)
				}
				if args.Verbose {
					logger.Println("Running target:", "Build:AllImages")
				}
				
			arg0 := args.Args[x]
			x++
			arg1 := args.Args[x]
			x++
			arg2 := args.Args[x]
			x++
				wrapFn := func(ctx _context.Context) error {
					return Build{}.AllImages(arg0, arg1, arg2)
				}
				ret := runTarget(logger, wrapFn)
				handleError(logger, ret)
			case "build:allimagesdev":
				expected := x + 0
				if expected > len(args.Args) {
					// note that expected and args at this point include the arg for the target itself
					// so we subtract 1 here to show the number of args without the target.
					logger.Printf("not enough arguments for target \"Build:AllImagesDev\", expected %v, got %v\n", expected-1, len(args.Args)-1)
					_os.Exit(2)
				}
				if args.Verbose {
					logger.Println("Running target:", "Build:AllImagesDev")
				}
				
				wrapFn := func(ctx _context.Context) error {
					return Build{}.AllImagesDev()
				}
				ret := runTarget(logger, wrapFn)
				handleError(logger, ret)
			case "build:apibin":
				expected := x + 1
				if expected > len(args.Args) {
					// note that expected and args at this point include the arg for the target itself
					// so we subtract 1 here to show the number of args without the target.
					logger.Printf("not enough arguments for target \"Build:ApiBin\", expected %v, got %v\n", expected-1, len(args.Args)-1)
					_os.Exit(2)
				}
				if args.Verbose {
					logger.Println("Running target:", "Build:ApiBin")
				}
				
			arg0 := args.Args[x]
			x++
				wrapFn := func(ctx _context.Context) error {
					return Build{}.ApiBin(arg0)
				}
				ret := runTarget(logger, wrapFn)
				handleError(logger, ret)
			case "build:apibindev":
				expected := x + 0
				if expected > len(args.Args) {
					// note that expected and args at this point include the arg for the target itself
					// so we subtract 1 here to show the number of args without the target.
					logger.Printf("not enough arguments for target \"Build:ApiBinDev\", expected %v, got %v\n", expected-1, len(args.Args)-1)
					_os.Exit(2)
				}
				if args.Verbose {
					logger.Println("Running target:", "Build:ApiBinDev")
				}
				
				wrapFn := func(ctx _context.Context) error {
					return Build{}.ApiBinDev()
				}
				ret := runTarget(logger, wrapFn)
				handleError(logger, ret)
			case "build:apibinrelease":
				expected := x + 0
				if expected > len(args.Args) {
					// note that expected and args at this point include the arg for the target itself
					// so we subtract 1 here to show the number of args without the target.
					logger.Printf("not enough arguments for target \"Build:ApiBinRelease\", expected %v, got %v\n", expected-1, len(args.Args)-1)
					_os.Exit(2)
				}
				if args.Verbose {
					logger.Println("Running target:", "Build:ApiBinRelease")
				}
				
				wrapFn := func(ctx _context.Context) error {
					return Build{}.ApiBinRelease()
				}
				ret := runTarget(logger, wrapFn)
				handleError(logger, ret)
			case "build:apiimage":
				expected := x + 3
				if expected > len(args.Args) {
					// note that expected and args at this point include the arg for the target itself
					// so we subtract 1 here to show the number of args without the target.
					logger.Printf("not enough arguments for target \"Build:ApiImage\", expected %v, got %v\n", expected-1, len(args.Args)-1)
					_os.Exit(2)
				}
				if args.Verbose {
					logger.Println("Running target:", "Build:ApiImage")
				}
				
			arg0 := args.Args[x]
			x++
			arg1 := args.Args[x]
			x++
			arg2 := args.Args[x]
			x++
				wrapFn := func(ctx _context.Context) error {
					return Build{}.ApiImage(arg0, arg1, arg2)
				}
				ret := runTarget(logger, wrapFn)
				handleError(logger, ret)
			case "build:apiimagedev":
				expected := x + 0
				if expected > len(args.Args) {
					// note that expected and args at this point include the arg for the target itself
					// so we subtract 1 here to show the number of args without the target.
					logger.Printf("not enough arguments for target \"Build:ApiImageDev\", expected %v, got %v\n", expected-1, len(args.Args)-1)
					_os.Exit(2)
				}
				if args.Verbose {
					logger.Println("Running target:", "Build:ApiImageDev")
				}
				
				wrapFn := func(ctx _context.Context) error {
					return Build{}.ApiImageDev()
				}
				ret := runTarget(logger, wrapFn)
				handleError(logger, ret)
			case "build:apiimagerelease":
				expected := x + 0
				if expected > len(args.Args) {
					// note that expected and args at this point include the arg for the target itself
					// so we subtract 1 here to show the number of args without the target.
					logger.Printf("not enough arguments for target \"Build:ApiImageRelease\", expected %v, got %v\n", expected-1, len(args.Args)-1)
					_os.Exit(2)
				}
				if args.Verbose {
					logger.Println("Running target:", "Build:ApiImageRelease")
				}
				
				wrapFn := func(ctx _context.Context) error {
					return Build{}.ApiImageRelease()
				}
				ret := runTarget(logger, wrapFn)
				handleError(logger, ret)
			case "build:dbmigratorbin":
				expected := x + 1
				if expected > len(args.Args) {
					// note that expected and args at this point include the arg for the target itself
					// so we subtract 1 here to show the number of args without the target.
					logger.Printf("not enough arguments for target \"Build:DbMigratorBin\", expected %v, got %v\n", expected-1, len(args.Args)-1)
					_os.Exit(2)
				}
				if args.Verbose {
					logger.Println("Running target:", "Build:DbMigratorBin")
				}
				
			arg0 := args.Args[x]
			x++
				wrapFn := func(ctx _context.Context) error {
					return Build{}.DbMigratorBin(arg0)
				}
				ret := runTarget(logger, wrapFn)
				handleError(logger, ret)
			case "build:dbmigratorbindev":
				expected := x + 0
				if expected > len(args.Args) {
					// note that expected and args at this point include the arg for the target itself
					// so we subtract 1 here to show the number of args without the target.
					logger.Printf("not enough arguments for target \"Build:DbMigratorBinDev\", expected %v, got %v\n", expected-1, len(args.Args)-1)
					_os.Exit(2)
				}
				if args.Verbose {
					logger.Println("Running target:", "Build:DbMigratorBinDev")
				}
				
				wrapFn := func(ctx _context.Context) error {
					return Build{}.DbMigratorBinDev()
				}
				ret := runTarget(logger, wrapFn)
				handleError(logger, ret)
			case "build:dbmigratorbinrelease":
				expected := x + 0
				if expected > len(args.Args) {
					// note that expected and args at this point include the arg for the target itself
					// so we subtract 1 here to show the number of args without the target.
					logger.Printf("not enough arguments for target \"Build:DbMigratorBinRelease\", expected %v, got %v\n", expected-1, len(args.Args)-1)
					_os.Exit(2)
				}
				if args.Verbose {
					logger.Println("Running target:", "Build:DbMigratorBinRelease")
				}
				
				wrapFn := func(ctx _context.Context) error {
					return Build{}.DbMigratorBinRelease()
				}
				ret := runTarget(logger, wrapFn)
				handleError(logger, ret)
			case "build:dbmigratorimage":
				expected := x + 3
				if expected > len(args.Args) {
					// note that expected and args at this point include the arg for the target itself
					// so we subtract 1 here to show the number of args without the target.
					logger.Printf("not enough arguments for target \"Build:DbMigratorImage\", expected %v, got %v\n", expected-1, len(args.Args)-1)
					_os.Exit(2)
				}
				if args.Verbose {
					logger.Println("Running target:", "Build:DbMigratorImage")
				}
				
			arg0 := args.Args[x]
			x++
			arg1 := args.Args[x]
			x++
			arg2 := args.Args[x]
			x++
				wrapFn := func(ctx _context.Context) error {
					return Build{}.DbMigratorImage(arg0, arg1, arg2)
				}
				ret := runTarget(logger, wrapFn)
				handleError(logger, ret)
			case "build:dbmigratorimagedev":
				expected := x + 0
				if expected > len(args.Args) {
					// note that expected and args at this point include the arg for the target itself
					// so we subtract 1 here to show the number of args without the target.
					logger.Printf("not enough arguments for target \"Build:DbMigratorImageDev\", expected %v, got %v\n", expected-1, len(args.Args)-1)
					_os.Exit(2)
				}
				if args.Verbose {
					logger.Println("Running target:", "Build:DbMigratorImageDev")
				}
				
				wrapFn := func(ctx _context.Context) error {
					return Build{}.DbMigratorImageDev()
				}
				ret := runTarget(logger, wrapFn)
				handleError(logger, ret)
			case "build:dbmigratorimagerelease":
				expected := x + 0
				if expected > len(args.Args) {
					// note that expected and args at this point include the arg for the target itself
					// so we subtract 1 here to show the number of args without the target.
					logger.Printf("not enough arguments for target \"Build:DbMigratorImageRelease\", expected %v, got %v\n", expected-1, len(args.Args)-1)
					_os.Exit(2)
				}
				if args.Verbose {
					logger.Println("Running target:", "Build:DbMigratorImageRelease")
				}
				
				wrapFn := func(ctx _context.Context) error {
					return Build{}.DbMigratorImageRelease()
				}
				ret := runTarget(logger, wrapFn)
				handleError(logger, ret)
			case "build:djangocontrollerbin":
				expected := x + 1
				if expected > len(args.Args) {
					// note that expected and args at this point include the arg for the target itself
					// so we subtract 1 here to show the number of args without the target.
					logger.Printf("not enough arguments for target \"Build:DjangoControllerBin\", expected %v, got %v\n", expected-1, len(args.Args)-1)
					_os.Exit(2)
				}
				if args.Verbose {
					logger.Println("Running target:", "Build:DjangoControllerBin")
				}
				
			arg0 := args.Args[x]
			x++
				wrapFn := func(ctx _context.Context) error {
					return Build{}.DjangoControllerBin(arg0)
				}
				ret := runTarget(logger, wrapFn)
				handleError(logger, ret)
			case "build:djangocontrollerbindev":
				expected := x + 0
				if expected > len(args.Args) {
					// note that expected and args at this point include the arg for the target itself
					// so we subtract 1 here to show the number of args without the target.
					logger.Printf("not enough arguments for target \"Build:DjangoControllerBinDev\", expected %v, got %v\n", expected-1, len(args.Args)-1)
					_os.Exit(2)
				}
				if args.Verbose {
					logger.Println("Running target:", "Build:DjangoControllerBinDev")
				}
				
				wrapFn := func(ctx _context.Context) error {
					return Build{}.DjangoControllerBinDev()
				}
				ret := runTarget(logger, wrapFn)
				handleError(logger, ret)
			case "build:djangocontrollerbinrelease":
				expected := x + 0
				if expected > len(args.Args) {
					// note that expected and args at this point include the arg for the target itself
					// so we subtract 1 here to show the number of args without the target.
					logger.Printf("not enough arguments for target \"Build:DjangoControllerBinRelease\", expected %v, got %v\n", expected-1, len(args.Args)-1)
					_os.Exit(2)
				}
				if args.Verbose {
					logger.Println("Running target:", "Build:DjangoControllerBinRelease")
				}
				
				wrapFn := func(ctx _context.Context) error {
					return Build{}.DjangoControllerBinRelease()
				}
				ret := runTarget(logger, wrapFn)
				handleError(logger, ret)
			case "build:djangocontrollerimage":
				expected := x + 3
				if expected > len(args.Args) {
					// note that expected and args at this point include the arg for the target itself
					// so we subtract 1 here to show the number of args without the target.
					logger.Printf("not enough arguments for target \"Build:DjangoControllerImage\", expected %v, got %v\n", expected-1, len(args.Args)-1)
					_os.Exit(2)
				}
				if args.Verbose {
					logger.Println("Running target:", "Build:DjangoControllerImage")
				}
				
			arg0 := args.Args[x]
			x++
			arg1 := args.Args[x]
			x++
			arg2 := args.Args[x]
			x++
				wrapFn := func(ctx _context.Context) error {
					return Build{}.DjangoControllerImage(arg0, arg1, arg2)
				}
				ret := runTarget(logger, wrapFn)
				handleError(logger, ret)
			case "build:djangocontrollerimagedev":
				expected := x + 0
				if expected > len(args.Args) {
					// note that expected and args at this point include the arg for the target itself
					// so we subtract 1 here to show the number of args without the target.
					logger.Printf("not enough arguments for target \"Build:DjangoControllerImageDev\", expected %v, got %v\n", expected-1, len(args.Args)-1)
					_os.Exit(2)
				}
				if args.Verbose {
					logger.Println("Running target:", "Build:DjangoControllerImageDev")
				}
				
				wrapFn := func(ctx _context.Context) error {
					return Build{}.DjangoControllerImageDev()
				}
				ret := runTarget(logger, wrapFn)
				handleError(logger, ret)
			case "build:djangocontrollerimagerelease":
				expected := x + 0
				if expected > len(args.Args) {
					// note that expected and args at this point include the arg for the target itself
					// so we subtract 1 here to show the number of args without the target.
					logger.Printf("not enough arguments for target \"Build:DjangoControllerImageRelease\", expected %v, got %v\n", expected-1, len(args.Args)-1)
					_os.Exit(2)
				}
				if args.Verbose {
					logger.Println("Running target:", "Build:DjangoControllerImageRelease")
				}
				
				wrapFn := func(ctx _context.Context) error {
					return Build{}.DjangoControllerImageRelease()
				}
				ret := runTarget(logger, wrapFn)
				handleError(logger, ret)
			case "build:plugin":
				expected := x + 0
				if expected > len(args.Args) {
					// note that expected and args at this point include the arg for the target itself
					// so we subtract 1 here to show the number of args without the target.
					logger.Printf("not enough arguments for target \"Build:Plugin\", expected %v, got %v\n", expected-1, len(args.Args)-1)
					_os.Exit(2)
				}
				if args.Verbose {
					logger.Println("Running target:", "Build:Plugin")
				}
				
				wrapFn := func(ctx _context.Context) error {
					return Build{}.Plugin()
				}
				ret := runTarget(logger, wrapFn)
				handleError(logger, ret)
			case "build:pluginimage":
				expected := x + 3
				if expected > len(args.Args) {
					// note that expected and args at this point include the arg for the target itself
					// so we subtract 1 here to show the number of args without the target.
					logger.Printf("not enough arguments for target \"Build:PluginImage\", expected %v, got %v\n", expected-1, len(args.Args)-1)
					_os.Exit(2)
				}
				if args.Verbose {
					logger.Println("Running target:", "Build:PluginImage")
				}
				
			arg0 := args.Args[x]
			x++
			arg1 := args.Args[x]
			x++
			arg2 := args.Args[x]
			x++
				wrapFn := func(ctx _context.Context) error {
					return Build{}.PluginImage(arg0, arg1, arg2)
				}
				ret := runTarget(logger, wrapFn)
				handleError(logger, ret)
			case "build:pluginimagedev":
				expected := x + 0
				if expected > len(args.Args) {
					// note that expected and args at this point include the arg for the target itself
					// so we subtract 1 here to show the number of args without the target.
					logger.Printf("not enough arguments for target \"Build:PluginImageDev\", expected %v, got %v\n", expected-1, len(args.Args)-1)
					_os.Exit(2)
				}
				if args.Verbose {
					logger.Println("Running target:", "Build:PluginImageDev")
				}
				
				wrapFn := func(ctx _context.Context) error {
					return Build{}.PluginImageDev()
				}
				ret := runTarget(logger, wrapFn)
				handleError(logger, ret)
			case "build:pluginimagerelease":
				expected := x + 0
				if expected > len(args.Args) {
					// note that expected and args at this point include the arg for the target itself
					// so we subtract 1 here to show the number of args without the target.
					logger.Printf("not enough arguments for target \"Build:PluginImageRelease\", expected %v, got %v\n", expected-1, len(args.Args)-1)
					_os.Exit(2)
				}
				if args.Verbose {
					logger.Println("Running target:", "Build:PluginImageRelease")
				}
				
				wrapFn := func(ctx _context.Context) error {
					return Build{}.PluginImageRelease()
				}
				ret := runTarget(logger, wrapFn)
				handleError(logger, ret)
			case "build:tptctlbin":
				expected := x + 1
				if expected > len(args.Args) {
					// note that expected and args at this point include the arg for the target itself
					// so we subtract 1 here to show the number of args without the target.
					logger.Printf("not enough arguments for target \"Build:TptctlBin\", expected %v, got %v\n", expected-1, len(args.Args)-1)
					_os.Exit(2)
				}
				if args.Verbose {
					logger.Println("Running target:", "Build:TptctlBin")
				}
				
			arg0 := args.Args[x]
			x++
				wrapFn := func(ctx _context.Context) error {
					return Build{}.TptctlBin(arg0)
				}
				ret := runTarget(logger, wrapFn)
				handleError(logger, ret)
			case "build:tptctlbindev":
				expected := x + 0
				if expected > len(args.Args) {
					// note that expected and args at this point include the arg for the target itself
					// so we subtract 1 here to show the number of args without the target.
					logger.Printf("not enough arguments for target \"Build:TptctlBinDev\", expected %v, got %v\n", expected-1, len(args.Args)-1)
					_os.Exit(2)
				}
				if args.Verbose {
					logger.Println("Running target:", "Build:TptctlBinDev")
				}
				
				wrapFn := func(ctx _context.Context) error {
					return Build{}.TptctlBinDev()
				}
				ret := runTarget(logger, wrapFn)
				handleError(logger, ret)
			case "build:tptctlbinrelease":
				expected := x + 0
				if expected > len(args.Args) {
					// note that expected and args at this point include the arg for the target itself
					// so we subtract 1 here to show the number of args without the target.
					logger.Printf("not enough arguments for target \"Build:TptctlBinRelease\", expected %v, got %v\n", expected-1, len(args.Args)-1)
					_os.Exit(2)
				}
				if args.Verbose {
					logger.Println("Running target:", "Build:TptctlBinRelease")
				}
				
				wrapFn := func(ctx _context.Context) error {
					return Build{}.TptctlBinRelease()
				}
				ret := runTarget(logger, wrapFn)
				handleError(logger, ret)
			case "dev:generateswaggerdocs":
				expected := x + 0
				if expected > len(args.Args) {
					// note that expected and args at this point include the arg for the target itself
					// so we subtract 1 here to show the number of args without the target.
					logger.Printf("not enough arguments for target \"Dev:GenerateSwaggerDocs\", expected %v, got %v\n", expected-1, len(args.Args)-1)
					_os.Exit(2)
				}
				if args.Verbose {
					logger.Println("Running target:", "Dev:GenerateSwaggerDocs")
				}
				
				wrapFn := func(ctx _context.Context) error {
					return Dev{}.GenerateSwaggerDocs()
				}
				ret := runTarget(logger, wrapFn)
				handleError(logger, ret)
			case "dev:loadimage":
				expected := x + 2
				if expected > len(args.Args) {
					// note that expected and args at this point include the arg for the target itself
					// so we subtract 1 here to show the number of args without the target.
					logger.Printf("not enough arguments for target \"Dev:LoadImage\", expected %v, got %v\n", expected-1, len(args.Args)-1)
					_os.Exit(2)
				}
				if args.Verbose {
					logger.Println("Running target:", "Dev:LoadImage")
				}
				
			arg0 := args.Args[x]
			x++
			arg1 := args.Args[x]
			x++
				wrapFn := func(ctx _context.Context) error {
					return Dev{}.LoadImage(arg0, arg1)
				}
				ret := runTarget(logger, wrapFn)
				handleError(logger, ret)
			case "dev:localregistrydown":
				expected := x + 0
				if expected > len(args.Args) {
					// note that expected and args at this point include the arg for the target itself
					// so we subtract 1 here to show the number of args without the target.
					logger.Printf("not enough arguments for target \"Dev:LocalRegistryDown\", expected %v, got %v\n", expected-1, len(args.Args)-1)
					_os.Exit(2)
				}
				if args.Verbose {
					logger.Println("Running target:", "Dev:LocalRegistryDown")
				}
				
				wrapFn := func(ctx _context.Context) error {
					return Dev{}.LocalRegistryDown()
				}
				ret := runTarget(logger, wrapFn)
				handleError(logger, ret)
			case "dev:localregistryup":
				expected := x + 0
				if expected > len(args.Args) {
					// note that expected and args at this point include the arg for the target itself
					// so we subtract 1 here to show the number of args without the target.
					logger.Printf("not enough arguments for target \"Dev:LocalRegistryUp\", expected %v, got %v\n", expected-1, len(args.Args)-1)
					_os.Exit(2)
				}
				if args.Verbose {
					logger.Println("Running target:", "Dev:LocalRegistryUp")
				}
				
				wrapFn := func(ctx _context.Context) error {
					return Dev{}.LocalRegistryUp()
				}
				ret := runTarget(logger, wrapFn)
				handleError(logger, ret)
			case "install:plugin":
				expected := x + 0
				if expected > len(args.Args) {
					// note that expected and args at this point include the arg for the target itself
					// so we subtract 1 here to show the number of args without the target.
					logger.Printf("not enough arguments for target \"Install:Plugin\", expected %v, got %v\n", expected-1, len(args.Args)-1)
					_os.Exit(2)
				}
				if args.Verbose {
					logger.Println("Running target:", "Install:Plugin")
				}
				
				wrapFn := func(ctx _context.Context) error {
					return Install{}.Plugin()
				}
				ret := runTarget(logger, wrapFn)
				handleError(logger, ret)
			case "package:allmanifests":
				expected := x + 3
				if expected > len(args.Args) {
					// note that expected and args at this point include the arg for the target itself
					// so we subtract 1 here to show the number of args without the target.
					logger.Printf("not enough arguments for target \"Package:AllManifests\", expected %v, got %v\n", expected-1, len(args.Args)-1)
					_os.Exit(2)
				}
				if args.Verbose {
					logger.Println("Running target:", "Package:AllManifests")
				}
				
			arg0 := args.Args[x]
			x++
			arg1 := args.Args[x]
			x++
			arg2 := args.Args[x]
			x++
				wrapFn := func(ctx _context.Context) error {
					return Package{}.AllManifests(arg0, arg1, arg2)
				}
				ret := runTarget(logger, wrapFn)
				handleError(logger, ret)
			case "package:manifest":
				expected := x + 4
				if expected > len(args.Args) {
					// note that expected and args at this point include the arg for the target itself
					// so we subtract 1 here to show the number of args without the target.
					logger.Printf("not enough arguments for target \"Package:Manifest\", expected %v, got %v\n", expected-1, len(args.Args)-1)
					_os.Exit(2)
				}
				if args.Verbose {
					logger.Println("Running target:", "Package:Manifest")
				}
				
			arg0 := args.Args[x]
			x++
			arg1 := args.Args[x]
			x++
			arg2 := args.Args[x]
			x++
			arg3 := args.Args[x]
			x++
				wrapFn := func(ctx _context.Context) error {
					return Package{}.Manifest(arg0, arg1, arg2, arg3)
				}
				ret := runTarget(logger, wrapFn)
				handleError(logger, ret)
			case "test:race":
				expected := x + 0
				if expected > len(args.Args) {
					// note that expected and args at this point include the arg for the target itself
					// so we subtract 1 here to show the number of args without the target.
					logger.Printf("not enough arguments for target \"Test:Race\", expected %v, got %v\n", expected-1, len(args.Args)-1)
					_os.Exit(2)
				}
				if args.Verbose {
					logger.Println("Running target:", "Test:Race")
				}
				
				wrapFn := func(ctx _context.Context) error {
					return Test{}.Race()
				}
				ret := runTarget(logger, wrapFn)
				handleError(logger, ret)
			case "test:unit":
				expected := x + 0
				if expected > len(args.Args) {
					// note that expected and args at this point include the arg for the target itself
					// so we subtract 1 here to show the number of args without the target.
					logger.Printf("not enough arguments for target \"Test:Unit\", expected %v, got %v\n", expected-1, len(args.Args)-1)
					_os.Exit(2)
				}
				if args.Verbose {
					logger.Println("Running target:", "Test:Unit")
				}
				
				wrapFn := func(ctx _context.Context) error {
					return Test{}.Unit()
				}
				ret := runTarget(logger, wrapFn)
				handleError(logger, ret)
		
		default:
			logger.Printf("Unknown target specified: %q\n", target)
			_os.Exit(2)
		}
	}
}





package droidlogic_hdcp

import (
    "fmt"
    "android/soong/android"
    "android/soong/cc"
    "github.com/google/blueprint/proptools"
)

func init() {
    android.RegisterModuleType("tee_hdcp_go_defaults", tee_hdcp_DefaultsFactory)
}

func tee_hdcp_DefaultsFactory() (android.Module) {
    module := cc.DefaultsFactory()
    android.AddLoadHook(module, func(ctx android.LoadHookContext) {
        type props struct {
            Enabled *bool
            Proprietary *bool
            Shared_libs []string
            Init_rc []string
            Arch struct {
                Arm struct {
                    Srcs []string
                }
                Arm64 struct {
                    Srcs []string
                }
            }
        }

        p := &props{}
        vconfig := ctx.Config().VendorConfig("amlogic_vendorconfig")
        tdk_ver := vconfig.String("tdk_version")

        p.Enabled = proptools.BoolPtr(true)
        p.Proprietary = proptools.BoolPtr(true)
        p.Shared_libs = []string{"libteec"}
        p.Shared_libs = append(p.Shared_libs, "libcutils")

        if (ctx.Config().DeviceName() == "sabrina") {
            p.Enabled = proptools.BoolPtr(false)
            fmt.Println("No tee_hdcp for sabrina")
        } else if (ctx.Config().DeviceName() == "boreal") {
            p.Enabled = proptools.BoolPtr(false)
            fmt.Println("No tee_hdcp for boreal")
        }

        // Use TDK38 as default
        if tdk_ver == "" {
            tdk_ver = "TDK38"
        }

        if (tdk_ver == "TDK24") || (tdk_ver == "TDK38") {
            p.Arch.Arm.Srcs = []string{"v3.8.0/bin/tee_hdcp"}
            p.Arch.Arm64.Srcs = []string{"v3.8.0/bin64/tee_hdcp"}
            p.Init_rc = []string{"v3.8.0/tee_hdcp.rc"}
        } else if (tdk_ver == "TDK318") {
            p.Arch.Arm.Srcs = []string{"v3.18.0/bin/tee_hdcp"}
            p.Arch.Arm64.Srcs = []string{"v3.18.0/bin64/tee_hdcp"}
            p.Init_rc = []string{"v3.18.0/tee_hdcp.rc"}
        } else if (tdk_ver == "TDK44") {
            p.Arch.Arm.Srcs = []string{"v4.4.0/bin/tee_hdcp"}
            p.Arch.Arm64.Srcs = []string{"v4.4.0/bin64/tee_hdcp"}
            p.Init_rc = []string{"v4.4.0/tee_hdcp.rc"}
        } else {
            fmt.Println("No tee_hdcp for unknown TDK version")
            p.Enabled = proptools.BoolPtr(false)
        }

        ctx.AppendProperties(p)
    })
    return module
}

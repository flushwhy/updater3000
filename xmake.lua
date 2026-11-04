add_requires("luajit")
add_requires("libcurl >=7.85.0")

local pub_key = "3a932e37d886da172127f6df5a7fac8531886060ad540feb299d6f3fca02b579"

local mono = {
    "src/monocypher.c",
    "src/monocypher-ed25519.c"
}

target("updater3000")
    set_kind("shared")
    set_basename("updater3000")
    add_files(
        "src/main.c",
        "src/lua_manger.c",
        "src/verify.c",
        "src/download.c",
        table.unpack(mono)
    )
    add_includedirs("include")
    set_languages("c11")
    set_warnings("all", "extra")
    add_defines('PUB_KEY="' .. pub_key .. '"')
    add_defines("_CRT_SECURE_NO_WARNINGS")
    add_packages("luajit", "libcurl")
    if is_mode("debug") then
        add_defines("UPDATER_SKIP_SCRIPT_SIG")
    end

target("keygen")
    set_kind("binary")
    add_files("tools/keygen.c", table.unpack(mono))
    add_includedirs("include")
    set_languages("c11")
    set_warnings("all", "extra")
    add_defines("_CRT_SECURE_NO_WARNINGS")

target("signer")
    set_kind("binary")
    add_files("tools/signer.c", table.unpack(mono))
    add_includedirs("include")
    set_languages("c11")
    set_warnings("all", "extra")
    add_defines("_CRT_SECURE_NO_WARNINGS")

target("test_host")
    set_kind("binary")
    set_rundir("$(builddir)/windows/x64/$(mode)")
    add_files("tools/test_host.c")
    add_includedirs("include")
    set_languages("c11")
    set_warnings("all", "extra")
    add_defines("_CRT_SECURE_NO_WARNINGS")
    add_deps("updater3000")

target("test_download")
    set_kind("binary")
    set_rundir("$(builddir)/windows/x64/$(mode)")
    add_files("tools/test_download.c")
    add_includedirs("include")
    set_languages("c11")
    set_warnings("all", "extra")
    add_defines("_CRT_SECURE_NO_WARNINGS")
    add_packages("luajit", "libcurl")

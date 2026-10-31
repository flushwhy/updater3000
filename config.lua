if is_mode("debug") then
    add_defines("UPDATER_SKIP_SCRIPT_SIG")
end


print("Checking for remote updates...")

local update_url  = "https://example.com/releases/latest/update.dat"
local sig_url     = "https://example.com/releases/latest/update.dat.sig"
local update_file = "update.dat"
local sig_file    = "update.dat.sig"

-- Step 1: Download the update payload
local ok = updater.download(update_url, update_file)
if not ok then
    print("Failed to download update.")
    return
end
print("Update downloaded.")

-- Step 2: Download its signature
ok = updater.download(sig_url, sig_file)
if not ok then
    print("Failed to download signature.")
    return
end
print("Signature downloaded.")

-- Step 3: Verify signature before doing anything with the file
local valid = updater.verify_signature(update_file, sig_file)
if not valid then
    print("Signature verification FAILED. Aborting update.")
    return
end

print("Signature verified. Applying update...")
-- Add your apply/install logic here (e.g. os.rename, shell exec, etc.)

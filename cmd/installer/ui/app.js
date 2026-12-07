const I18N = {
  en: {
    install_title: "Install Smurfy",
    update_title: "Update Smurfy",
    install_subtitle: "Fast, private Riot Games account switcher for Windows.",
    install_location: "Install location",
    browse: "Browse",
    opt_desktop: "Create Desktop shortcut",
    opt_startmenu: "Add to Start Menu",
    no_admin_hint: "Per-user install · No admin required",
    install_btn: "Install Smurfy",
    update_btn: "Update Smurfy",
    uninstall_title: "Uninstall Smurfy",
    uninstall_subtitle: "Remove Smurfy and its shortcuts from this computer.",
    opt_remove_data: "Also delete saved Riot account sessions (%AppData%\\V-Shift)",
    cancel: "Cancel",
    uninstall_btn: "Uninstall",
    launch_now: "Launch Smurfy now",
    finish: "Finish",
    close: "Close",
    done_install_title: "Smurfy is ready",
    done_install_sub: "Installation completed successfully.",
    done_uninstall_title: "Smurfy uninstalled",
    done_uninstall_sub: "Smurfy has been removed from this computer.",
    step_stopping: "Closing running Smurfy...",
    step_extracting: "Extracting Smurfy.exe...",
    step_uninstaller: "Setting up uninstaller...",
    step_shortcuts: "Creating shortcuts...",
    step_registering: "Registering with Windows...",
    step_complete: "Installation complete",
    step_removing_shortcuts: "Removing shortcuts...",
    step_removing_files: "Removing program files...",
    step_unregistering: "Cleaning up registry...",
    step_uninstalled: "Uninstall complete",
  },
  th: {
    install_title: "ติดตั้ง Smurfy",
    update_title: "อัปเดต Smurfy",
    install_subtitle: "ตัวสลับบัญชี Riot Games ที่รวดเร็วและเป็นส่วนตัวสำหรับ Windows",
    install_location: "โฟลเดอร์สำหรับติดตั้ง",
    browse: "เลือก...",
    opt_desktop: "สร้างชอร์ตคัตบนหน้าจอ (Desktop)",
    opt_startmenu: "เพิ่มใน Start Menu",
    no_admin_hint: "ติดตั้งเฉพาะผู้ใช้ปัจจุบัน · ไม่ต้องใช้สิทธิ์ Admin",
    install_btn: "ติดตั้ง Smurfy",
    update_btn: "อัปเดต Smurfy",
    uninstall_title: "ถอนการติดตั้ง Smurfy",
    uninstall_subtitle: "ลบโปรแกรม Smurfy และชอร์ตคัตออกจากเครื่องนี้",
    opt_remove_data: "ลบไฟล์เซสชันบัญชี Riot ที่บันทึกไว้ด้วย (%AppData%\\V-Shift)",
    cancel: "ยกเลิก",
    uninstall_btn: "ถอนการติดตั้ง",
    launch_now: "เปิดใช้งาน Smurfy ทันที",
    finish: "เสร็จสิ้น",
    close: "ปิด",
    done_install_title: "ติดตั้ง Smurfy เรียบร้อยแล้ว",
    done_install_sub: "พร้อมใช้งานสลับบัญชี Riot Games ได้ทันที",
    done_uninstall_title: "ถอนการติดตั้งเรียบร้อยแล้ว",
    done_uninstall_sub: "ลบ Smurfy ออกจากเครื่องของคุณแล้ว",
    step_stopping: "กำลังปิด Smurfy ที่เปิดอยู่...",
    step_extracting: "กำลังแตกไฟล์ Smurfy.exe...",
    step_uninstaller: "กำลังสร้างตัวถอนการติดตั้ง...",
    step_shortcuts: "กำลังสร้างชอร์ตคัต...",
    step_registering: "กำลังลงทะเบียนกับ Windows...",
    step_complete: "ติดตั้งเสร็จสมบูรณ์",
    step_removing_shortcuts: "กำลังลบชอร์ตคัต...",
    step_removing_files: "กำลังลบไฟล์โปรแกรม...",
    step_unregistering: "กำลังลบข้อมูลจาก Registry...",
    step_uninstalled: "ถอนการติดตั้งเสร็จสมบูรณ์",
  },
};

let lang = (navigator.language || "").toLowerCase().startsWith("th") ? "th" : "en";
let info = { version: "0.1.1", defaultDir: "", installedDir: "", alreadyInstalled: false, mode: "install" };
let activeFlow = "install";

const $ = (id) => document.getElementById(id);

function t(key) {
  return (I18N[lang] && I18N[lang][key]) || I18N.en[key] || key;
}

function applyLang() {
  document.documentElement.lang = lang;
  document.querySelectorAll("[data-i18n]").forEach((el) => {
    el.textContent = t(el.getAttribute("data-i18n"));
  });
  document.querySelectorAll(".lang-btn").forEach((btn) => {
    btn.classList.toggle("active", btn.dataset.lang === lang);
  });
  $("welcomeTitle").textContent = info.alreadyInstalled ? t("update_title") : t("install_title");
  $("welcomeSubtitle").textContent = t("install_subtitle");
  $("btnInstall").textContent = info.alreadyInstalled ? t("update_btn") : t("install_btn");
  if (activeFlow === "uninstall") {
    $("doneTitle").textContent = t("done_uninstall_title");
    $("doneSubtitle").textContent = t("done_uninstall_sub");
    $("btnFinish").textContent = t("close");
  } else {
    $("doneTitle").textContent = t("done_install_title");
    $("doneSubtitle").textContent = t("done_install_sub");
    $("btnFinish").textContent = t("finish");
  }
}

function showView(id) {
  ["viewWelcome", "viewUninstall", "viewProgress", "viewDone"].forEach((v) => {
    $(v).classList.toggle("hidden", v !== id);
  });
}

async function api(path, body) {
  const res = await fetch(path, body !== undefined ? {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  } : undefined);
  return res.json();
}

async function pollProgress() {
  for (;;) {
    const p = await api("/api/progress");
    $("progressPct").textContent = `${p.percent}%`;
    $("progressFill").style.width = `${p.percent}%`;
    $("progressStep").textContent = t(p.stepKey || "step_extracting");

    if (p.phase === "error") {
      const errEl = $("progressError");
      errEl.textContent = p.error || "Unknown error";
      errEl.classList.remove("hidden");
      return;
    }
    if (p.phase === "done") {
      await new Promise((r) => setTimeout(r, 260));
      $("doneLaunchWrap").classList.toggle("hidden", activeFlow === "uninstall");
      applyLang();
      showView("viewDone");
      return;
    }
    await new Promise((r) => setTimeout(r, 120));
  }
}

async function init() {
  info = await api("/api/info");
  activeFlow = info.mode === "uninstall" ? "uninstall" : "install";
  $("verBadge").textContent = `v${info.version}`;
  $("installDir").value = info.defaultDir || "";
  $("uninstallPath").textContent = info.installedDir || info.defaultDir || "";
  applyLang();
  showView(activeFlow === "uninstall" ? "viewUninstall" : "viewWelcome");
}

document.querySelectorAll(".lang-btn").forEach((btn) => {
  btn.addEventListener("click", () => {
    lang = btn.dataset.lang;
    applyLang();
  });
});

$("btnMin").addEventListener("click", () => void api("/api/window/minimize", {}));
$("btnClose").addEventListener("click", () => void api("/api/window/close", {}));
$("btnCancelUninstall").addEventListener("click", () => void api("/api/window/close", {}));

$("btnBrowse").addEventListener("click", async () => {
  const res = await api("/api/browse", { current: $("installDir").value });
  if (res && res.path) {
    $("installDir").value = res.path;
  }
});

$("btnInstall").addEventListener("click", async () => {
  activeFlow = "install";
  showView("viewProgress");
  const res = await api("/api/install", {
    installDir: $("installDir").value,
    desktopShortcut: $("chkDesktop").checked,
    startMenuShortcut: $("chkStartMenu").checked,
  });
  if (res && res.error) {
    $("progressError").textContent = res.error;
    $("progressError").classList.remove("hidden");
    return;
  }
  void pollProgress();
});

$("btnUninstall").addEventListener("click", async () => {
  activeFlow = "uninstall";
  showView("viewProgress");
  const res = await api("/api/uninstall", {
    removeUserData: $("chkRemoveData").checked,
  });
  if (res && res.error) {
    $("progressError").textContent = res.error;
    $("progressError").classList.remove("hidden");
    return;
  }
  void pollProgress();
});

$("btnFinish").addEventListener("click", async () => {
  if (activeFlow === "install" && $("chkLaunch").checked) {
    await api("/api/launch", { dir: $("installDir").value });
  } else {
    await api("/api/window/close", {});
  }
});

void init();

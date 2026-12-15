const byId = (id) => document.getElementById(id);
const value = (id) => byId(id).value.trim();
const setStatus = (message, kind = "") => {
  const status = byId("status");
  status.textContent = message;
  status.className = "status " + kind;
};
const callBackend = async (method, ...args) => {
  const fn = window.go?.main?.App?.[method];
  if (!fn) throw new Error("The desktop backend is not available. Start the application with Wails.");
  return fn(...args);
};
function mode() { return document.querySelector('input[name="mode"]:checked').value; }
function direction() { return document.querySelector('input[name="direction"]:checked').value; }
function updateMode() {
  const reverse = direction() === "chart-to-trk";
  const song = !reverse && mode() === "song";
  byId("trkSource").classList.toggle("hidden", reverse);
  byId("chartSource").classList.toggle("hidden", !reverse);
  byId("outputModeSwitch").classList.toggle("hidden", reverse);
  byId("chartOutput").classList.toggle("hidden", reverse || song);
  byId("trkOutput").classList.toggle("hidden", !reverse);
  byId("songOutput").classList.toggle("hidden", !song);
  byId("songModeLabel").classList.toggle("hidden", reverse);
  byId("songInfo").classList.toggle("hidden", reverse);
  byId("autoOffsetRow").classList.toggle("hidden", reverse);
  byId("manualOffsetField").classList.toggle("hidden", reverse);
  byId("offsetHint").classList.toggle("hidden", reverse);
  byId("autoOffset").disabled = reverse;
  byId("offset").disabled = reverse || byId("autoOffset").checked;
}
document.querySelectorAll('input[name="mode"], input[name="direction"]').forEach((item) => item.addEventListener("change", updateMode));
async function browse(method, target) {
  try {
    const selected = await callBackend(method);
    if (selected) byId(target).value = selected;
  } catch (error) { setStatus(error.message || String(error), "error"); }
}
byId("browseTRK").addEventListener("click", () => browse("SelectTRKFile", "trkPath"));
byId("browseChart").addEventListener("click", () => browse("SelectChartFile", "chartPath"));
async function loadCustomTracksDirectory() {
  try {
    const directory = await callBackend("CustomTracksDirectory");
    byId("customTracksDirectory").textContent = directory;
  } catch (error) {
    byId("customTracksDirectory").textContent = error.message || String(error);
  }
}
byId("browseAudio").addEventListener("click", () => browse("SelectAudioFile", "audioPath"));
byId("browseOutput").addEventListener("click", () => browse("SelectChartOutput", "outputPath"));
byId("browseDir").addEventListener("click", () => browse("SelectOutputDirectory", "outputDir"));
byId("autoOffset").addEventListener("change", (event) => { byId("offset").disabled = event.target.checked; });
byId("convert").addEventListener("click", async () => {
  const button = byId("convert");
  const reverse = direction() === "chart-to-trk";
  if (reverse) {
    if (!value("chartPath") || !value("trkFileName")) {
      setStatus("Select a .chart file and enter an output track filename.", "error"); return;
    }
    button.disabled = true;
    setStatus("Converting...");
    try {
      const result = await callBackend("ConvertReverseToCustomTracks", {
        inputPath: value("chartPath"),
        fixOverlappingSustains: byId("fixSustains").checked
      }, value("trkFileName"));
      let message = "Conversion completed: " + result.outputPath;
      try {
        await callBackend("OpenCustomTrackFolder", value("trkFileName"));
      } catch (openError) {
        message += " (Could not open the song folder: " + (openError.message || String(openError)) + ")";
      }
      setStatus(message, "success");
    } catch (error) { setStatus(error.message || String(error), "error"); }
    finally { button.disabled = false; }
    return;
  }
  if (!value("trkPath") || !value("name") || !value("artist") || !value("charter")) {
    setStatus("Select a TRK file and complete the required song information.", "error"); return;
  }
  if (mode() === "chart" && !value("outputPath")) { setStatus("Choose an output .chart file.", "error"); return; }
  if (mode() === "song" && (!value("audioPath") || !value("outputDir"))) {
    setStatus("Choose the original audio file and an output directory.", "error"); return;
  }
  const offset = Number(value("offset") || "0");
  if (!byId("autoOffset").checked && !Number.isFinite(offset)) { setStatus("Manual offset must be a valid number.", "error"); return; }
  const request = {
    inputPath: value("trkPath"),
    outputPath: mode() === "chart" ? value("outputPath") : "",
    audioPath: mode() === "song" ? value("audioPath") : "",
    outputDir: mode() === "song" ? value("outputDir") : "",
    metadata: {
      name: value("name"), artist: value("artist"), charter: value("charter"),
      album: value("album"), genre: value("genre"), year: value("year"),
      songLength: value("songLength"), diffGuitar: value("diffGuitar"),
      previewStartTime: value("previewStart"), icon: value("icon")
    },
    offsetSeconds: offset,
    autoOffset: byId("autoOffset").checked,
    fixOverlappingSustains: byId("fixSustains").checked
  };
  button.disabled = true;
  setStatus("Converting...");
  try {
    const result = await callBackend("Convert", request);
    setStatus("Conversion completed: " + result.outputPath, "success");
  } catch (error) { setStatus(error.message || String(error), "error"); }
  finally { button.disabled = false; }
});
updateMode();
loadCustomTracksDirectory();

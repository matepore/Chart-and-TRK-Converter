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
function updateMode() {
  const song = mode() === "song";
  byId("chartOutput").classList.toggle("hidden", song);
  byId("songOutput").classList.toggle("hidden", !song);
}
document.querySelectorAll('input[name="mode"]').forEach((item) => item.addEventListener("change", updateMode));
async function browse(method, target) {
  try {
    const selected = await callBackend(method);
    if (selected) byId(target).value = selected;
  } catch (error) { setStatus(error.message || String(error), "error"); }
}
byId("browseTRK").addEventListener("click", () => browse("SelectTRKFile", "trkPath"));
byId("browseAudio").addEventListener("click", () => browse("SelectAudioFile", "audioPath"));
byId("browseOutput").addEventListener("click", () => browse("SelectChartOutput", "outputPath"));
byId("browseDir").addEventListener("click", () => browse("SelectOutputDirectory", "outputDir"));
byId("autoOffset").addEventListener("change", (event) => { byId("offset").disabled = event.target.checked; });
byId("convert").addEventListener("click", async () => {
  const button = byId("convert");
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
      previewStartTime: value("previewStart"), icon: value("icon"), count: value("count")
    },
    offsetSeconds: offset,
    autoOffset: byId("autoOffset").checked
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

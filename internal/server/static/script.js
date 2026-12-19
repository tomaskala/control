const switchButton = document.querySelector("#switch");
const bootButton = document.querySelector("#boot");
const testButton = document.querySelector("#test");
const previewButton = document.querySelector("#preview");

const errorsView = document.querySelector("#errors");
const diffView = document.querySelector("#diff");
const stdoutView = document.querySelector("#stdout");
const stderrView = document.querySelector("#stderr");

async function sendRequest(endpoint) {
  try {
    const response = await fetch(endpoint, {
      method: "POST",
    });

    if (!response.ok) {
      errorsView.textContent = JSON.stringify({
        status: response.status,
        message: response.text(),
      }, null, 2);

      return;
    }

    const { logs: { stdout, stderr }, closureDiff } = await response.json();

    diffView.textContent = JSON.stringify(closureDiff, null, 2);
    stdoutView.textContent = stdout;
    stderrView.textContent = stderr;
  } catch (e) {
    errorsView.textContent = e.message;
  }
}

switchButton.addEventListener("click", async (e) => {
  await sendRequest("/switch");
});

bootButton.addEventListener("click", async (e) => {
  await sendRequest("/boot");
});

testButton.addEventListener("click", async (e) => {
  await sendRequest("/test");
});

previewButton.addEventListener("click", async (e) => {
  await sendRequest("/preview");
});

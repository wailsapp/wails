import { Call, Events } from "./wails/runtime.js";
const service = (method, ...args) => Call.ByName(`main.GreetService.${method}`, ...args);
const show = (id, text) => (document.getElementById(id).textContent = text);
const input = document.getElementById("name");

// Listen first: in the browser, a call waits until Go has been downloaded and started.
Events.On("greeted", (event) => show("event", `Event: ${event.data.name}`));
document.getElementById("form").addEventListener("submit", async (event) => {
  event.preventDefault();
  const name = input.value;
  try {
    show("result", await service("Greet", name));
    await service("Remember", name);
  } catch (error) {
    show("result", error.message);
  }
});

try {
  const name = await service("Recall");
  input.value ||= name;
} catch (error) {
  show("result", error.message);
}

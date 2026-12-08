// Greeter is the typed client generated from the Go service by `mygo generate`.
import { Greeter } from "./mygo";

document.body.textContent =
  await Greeter.greet("Ada");
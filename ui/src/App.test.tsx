import { renderToStaticMarkup } from "react-dom/server";
import { expect, test } from "vitest";
import { App } from "./App";

test("renders Hanabi placeholder", () => {
  expect(renderToStaticMarkup(<App />)).toContain("Hanabi");
});

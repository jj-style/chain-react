import { render, screen, within } from "@testing-library/react";
import Summary from "./summary";

const edge = {
  src: { id: 1, name: "Ana", Id: 10, Title: "Orbit", Character: "Sam" },
  dest: { id: 2, name: "Ben", Id: 10, Title: "Orbit", Character: "Lee" },
};

test("keeps the single-film summary for a chain without alternatives", () => {
  render(<Summary data={{ chain: [edge] }} />);

  expect(screen.getByRole("listitem")).toHaveTextContent(
    "Ana plays Sam in Orbit with Ben who plays Lee."
  );
  expect(screen.getByRole("link", { name: "Ana" })).toHaveAttribute(
    "href",
    "https://www.themoviedb.org/person/1"
  );
});

test("groups all shared films and their roles under one chain step", () => {
  const other = {
    src: { ...edge.src, Id: 20, Title: "Forest", Character: "Jo" },
    dest: { ...edge.dest, Id: 20, Title: "Forest", Character: "Max" },
  };
  const chain = [{ ...edge, alternatives: [other] }];
  render(<Summary data={{ chain }} />);

  const items = screen.getAllByRole("listitem");
  expect(items).toHaveLength(3);
  const [step, first, second] = items;
  expect(step).toContainElement(first);
  expect(step).toContainElement(second);
  expect(first).toHaveTextContent("Orbit as Sam and Lee");
  expect(second).toHaveTextContent("Forest as Jo and Max");
  expect(within(second).getByRole("link", { name: "Forest" })).toHaveAttribute(
    "href",
    "https://www.themoviedb.org/movie/20"
  );
});

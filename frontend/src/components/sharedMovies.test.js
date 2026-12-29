import { pathCreditIds } from "./sharedMovies";

test("highlights both actors' credits in every shared movie and chain step", () => {
  const film = (src, dest) => ({
    src: { CreditId: src },
    dest: { CreditId: dest },
  });
  const chain = [
    { ...film("a1", "b1"), alternatives: [film("a2", "b2")] },
    film("b3", "c3"),
  ];

  expect(pathCreditIds(chain)).toEqual(
    new Set(["a1", "b1", "a2", "b2", "b3", "c3"])
  );
});

test("highlights no credits before a chain has been verified", () => {
  expect(pathCreditIds(undefined).size).toBe(0);
});

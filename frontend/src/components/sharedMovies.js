export const sharedMovies = (edge) => [edge, ...(edge.alternatives ?? [])];

export const pathCreditIds = (chain) =>
  new Set(
    (chain ?? [])
      .flatMap(sharedMovies)
      .flatMap(({ src, dest }) => [src.CreditId, dest.CreditId])
  );

const CO_AUTHOR_TRAILER = /^co-authored-by:/im;

export default {
  extends: ["@commitlint/config-conventional"],
  plugins: [
    {
      rules: {
        // Authors own their commits, so co-author trailers are not accepted.
        "no-co-author": ({ raw }) => [
          !CO_AUTHOR_TRAILER.test(raw),
          "Co-Authored-By trailers are not allowed (see CONTRIBUTING.md)",
        ],
      },
    },
  ],
  rules: {
    "no-co-author": [2, "always"],
  },
};

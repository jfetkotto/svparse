// lrm: 5.6
// expect: pass
// A simple identifier starts with a letter or underscore and continues with
// letters, digits, "$" and underscores. It is case sensitive.
module m;
  wire a, A, _a, a_1, a$1, _$, abc_DEF_123, a$;
  assign a = 1'b0;
endmodule

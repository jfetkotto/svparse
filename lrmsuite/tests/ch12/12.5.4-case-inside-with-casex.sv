// lrm: 12.5.4
// expect: error
// kind: syntax
// error-line: 8
// inside is a form of case, casex and casez have no set membership form.
module m;
  int a, r;
  initial casex (a) inside 1: r = 1; endcase
endmodule

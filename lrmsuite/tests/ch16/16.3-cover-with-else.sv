// lrm: 16.3
// expect: error
// kind: syntax
// error-line: 7
module m;
  logic a;
  initial cover (a) $display("hit"); else $display("miss");
endmodule

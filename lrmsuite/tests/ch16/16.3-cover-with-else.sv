// lrm: 16.3
// expect: error
// kind: syntax
module m;
  logic a;
  initial cover (a) $display("hit"); else $display("miss");
endmodule

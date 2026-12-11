// lrm: 16.4.3
// expect: pass
module m;
  logic a, b;
  assert #0 (a == b);
  assert final (a == b);
  cover #0 (a);
endmodule

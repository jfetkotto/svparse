// lrm: 23.2.2.3
// expect: pass
// A non-ANSI port may be declared ref, with a data type or var
// (ref_declaration in Annex A.2.1.2).
module m(a, b, c);
  ref logic [3:0] a;
  ref var b;
  ref int c;
  always_comb a[0] = b;
endmodule

module top;
  logic [3:0] x;
  logic y;
  int z;
  m u(x, y, z);
endmodule

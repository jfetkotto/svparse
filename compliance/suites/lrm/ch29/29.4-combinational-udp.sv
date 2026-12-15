// lrm: 29.4
// expect: pass
// A combinational UDP's output is a function of its inputs alone; ? matches
// 0, 1 and x, and an unlisted input combination gives x.
primitive mux (output y, input s, a, b);
  table
    0 0 ? : 0;
    0 1 ? : 1;
    1 ? 0 : 0;
    1 ? 1 : 1;
  endtable
endprimitive
module m (input s, a, b, output y); mux u (y, s, a, b); endmodule

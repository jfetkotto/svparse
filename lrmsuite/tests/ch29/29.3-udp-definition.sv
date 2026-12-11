// lrm: 29.3 29.3.1 29.3.2 29.3.4 29.4
// expect: pass
primitive and2 (output y, input a, b);
  table
    0 0 : 0;
    0 1 : 0;
    1 0 : 0;
    1 1 : 1;
    x 0 : 0;
    0 x : 0;
  endtable
endprimitive
primitive mux (y, s, a, b);
  output y;
  input s, a, b;
  table
    0 0 ? : 0;
    0 1 ? : 1;
    1 ? 0 : 0;
    1 ? 1 : 1;
    ? 0 0 : 0;
    ? 1 1 : 1;
  endtable
endprimitive : mux
module m; wire y, a, b, s; and2 u (y, a, b); mux u2 (y, s, a, b); endmodule

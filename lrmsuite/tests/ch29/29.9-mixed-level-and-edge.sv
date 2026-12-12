// lrm: 29.9
// expect: pass
// A UDP may mix level-sensitive rows (a clear) and edge-sensitive rows (a
// clock); the level rows take priority.
primitive dff_clr (output reg q, input d, clk, clr);
  table
    ? ? 1 : ? : 0;
    ? ? (10) : ? : -;
    0 r 0 : ? : 0;
    1 r 0 : ? : 1;
    ? f 0 : ? : -;
    * ? 0 : ? : -;
  endtable
endprimitive
module m (input d, clk, clr, output q); dff_clr u (q, d, clk, clr); endmodule

// lrm: A.5
// expect: pass
primitive c (output y, input a, b);
  table 0 0 : 0; 1 1 : 1; endtable
endprimitive
primitive s (output reg q, input d, clk);
  initial q = 1'b0;
  table ? (01) : ? : -; endtable
endprimitive
module m; wire y, a, b; c u (y, a, b); endmodule

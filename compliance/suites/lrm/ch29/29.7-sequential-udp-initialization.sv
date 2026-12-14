// lrm: 29.7 29.3.3
// expect: pass
// An initial statement in a sequential UDP sets the output when simulation
// starts.
primitive t (output reg q, input d, clk);
  initial q = 1'b1;
  table
    ? (01) : ? : -;
    ? (10) : ? : -;
  endtable
endprimitive
module m (input d, clk, output q); t u (q, d, clk); endmodule

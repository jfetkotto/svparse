// lrm: 29.5
// expect: pass
// A level-sensitive sequential UDP has the current state field, and - keeps
// the output.
primitive latch (output reg q, input d, en);
  table
    1 1 : ? : 1;
    0 1 : ? : 0;
    ? 0 : ? : -;
  endtable
endprimitive
module m (input d, en, output q); latch u (q, d, en); endmodule

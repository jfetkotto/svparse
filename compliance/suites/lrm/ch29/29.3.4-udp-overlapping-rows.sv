// lrm: 29.3.4
// expect: error
// kind: semantic
// error-line: 9 10
// Two rows overlap through ? and the r shorthand: for d = 0, a rising clk and
// a current state of 1, the first keeps 1 and the second gives 0.
primitive p (output reg q, input d, clk);
  table
    ? r : ? : -;
    0 (01) : ? : 0;
  endtable
endprimitive

// lrm: A.5.3
// expect: pass
// A UDP body is a table of level and edge entries, after an optional initial
// statement.
primitive s1 (output reg q, input d, clk);
  initial q = 0;
  table
    ? (01) : ? : -;
    0 (01) : ? : 0;
    1 (01) : ? : 1;
    * ? : ? : -;
    ? f : ? : -;
    ? p : ? : -;
    ? n : ? : -;
    b b : ? : -;
    ? (x1) : ? : 1;
  endtable
endprimitive

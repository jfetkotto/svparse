// lrm: A.5.2
// expect: pass
// A UDP output is first, may be a reg for a sequential UDP, and inputs follow.
primitive s2 (q, d, clk);
  output q; reg q;
  input d, clk;
  table ? r : ? : -; endtable
endprimitive
primitive s1 (output reg q = 0, input d, clk);
  table ? r : ? : -; endtable
endprimitive

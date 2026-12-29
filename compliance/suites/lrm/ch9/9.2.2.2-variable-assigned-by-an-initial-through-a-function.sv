// lrm: 9.2.2.2 13.4
// expect: error
// kind: semantic
// error-line: 11
// v "shall not be assigned by any other process", and the initial does, by g.
module top(input int a);
  int v;
  function automatic void g(); v = 1; endfunction
  initial g();

  always_comb v = a;
endmodule

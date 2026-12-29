// lrm: 6.5
// expect: error
// kind: semantic
// error-line: 10
// It is an error to mix procedural and continuous assignments to one variable.
module top(input int a);
  int v;
  function automatic void g(); v = 1; endfunction
  assign v = a;
  initial g();
endmodule

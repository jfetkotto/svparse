// lrm: 13.4 6.19 23.9
// expect: error
// kind: semantic
// error-line: 10
// The names of an enum argument are local to the function.
module top;
  function automatic int f(enum {A, B} x);
    return x == B;
  endfunction
  localparam int k = B;
endmodule

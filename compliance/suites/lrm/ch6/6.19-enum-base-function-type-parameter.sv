// lrm: 6.19
// expect: error
// kind: semantic
// error-line: 9
// A type parameter of a function cannot be overridden, so it is its declared type.
module m;
  function automatic int f();
    parameter type P = real;
    typedef enum P {A, B} e_t;
    e_t e; e = B; return int'(e);
  endfunction
endmodule

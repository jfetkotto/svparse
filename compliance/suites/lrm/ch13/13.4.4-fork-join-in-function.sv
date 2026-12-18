// lrm: 13.4.4
// expect: error
// kind: semantic
// error-line: 7
// Only join_none may appear in a function.
module m;
  function void f(); fork #1; join endfunction
endmodule

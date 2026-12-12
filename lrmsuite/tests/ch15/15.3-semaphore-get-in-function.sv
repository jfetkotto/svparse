// lrm: 15.3.3 13.4
// expect: error
// kind: semantic
// error-line: 8
// get blocks, so a function cannot call it.
module m;
  semaphore s;
  function void f(); s.get(); endfunction
endmodule

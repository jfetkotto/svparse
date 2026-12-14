// lrm: 15.3
// expect: error
// kind: semantic
// error-line: 7
module m;
  semaphore s;
  initial s.lock();
endmodule

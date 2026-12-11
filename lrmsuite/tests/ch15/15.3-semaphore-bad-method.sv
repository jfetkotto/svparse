// lrm: 15.3
// expect: error
// kind: semantic
module m;
  semaphore s;
  initial s.lock();
endmodule

// lrm: 9.7
// expect: error
// kind: semantic
// error-line: 8
// A process object is made by running a process, never with new.
module m;
  process p;
  initial p = new;
endmodule

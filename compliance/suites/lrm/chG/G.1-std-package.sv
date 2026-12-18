// lrm: G.1 G.2
// expect: pass
// The built-in classes and randomize live in package std, which every scope
// imports.
module m;
  std::semaphore s;
  semaphore s2;
endmodule

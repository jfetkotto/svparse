// lrm: 26.2
// expect: error
// kind: semantic
// error-line: 9
// A package is not part of the hierarchy, and refers only to what it
// declares or imports: f of top is not found from p::g, though top is the
// module that calls g.
package p;
  function automatic int g(); return f(1); endfunction
endpackage
module top;
  function automatic int f(int x); return x; endfunction
  int n;
  initial n = p::g();
endmodule

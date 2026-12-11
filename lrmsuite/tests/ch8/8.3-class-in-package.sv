// lrm: 8.3 26.2
// expect: pass
package p;
  class C; int x; endclass
endpackage
module m;
  p::C c;
  initial begin c = new; c.x = 1; end
endmodule

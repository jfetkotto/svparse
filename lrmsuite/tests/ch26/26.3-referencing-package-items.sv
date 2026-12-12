// lrm: 26.3 26.4
// expect: pass
package p; int a; int b; typedef int myint; endpackage
module m1;
  import p::a;
  import p::b, p::myint;
  initial a = 1;
endmodule
module m2;
  import p::*;
  myint x;
  initial begin a = 1; b = 2; end
endmodule
module m3 import p::*; (input myint i);
endmodule
module m5 import p::*; #(parameter myint P = 1) (input myint i); endmodule

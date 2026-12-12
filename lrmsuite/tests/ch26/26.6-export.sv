// lrm: 26.6
// expect: pass
package p1; int a; typedef int t; endpackage
package p2;
  import p1::*;
  export p1::a;
endpackage
package p3;
  import p1::*;
  export p1::*;
endpackage
package p4;
  import p2::*;
  export p2::*;
endpackage
package p5;
  import p1::a;
  export *::*;
endpackage
module m;
  import p2::*;
  initial a = 1;
endmodule

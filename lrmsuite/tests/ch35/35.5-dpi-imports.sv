// lrm: 35.2 35.5 35.5.1 35.5.2 35.5.3 35.5.4 35.5.5 35.5.6
// expect: pass
module m;
  import "DPI-C" function void f0();
  import "DPI-C" function int f1(int a);
  import "DPI-C" pure function int f2(int a, int b);
  import "DPI-C" context function int f3(input int a, output int b, inout int c);
  import "DPI-C" function real f4(real r);
  import "DPI-C" function string f5(string s);
  import "DPI-C" function chandle f6(chandle h);
  import "DPI-C" function void f7(input bit [7:0] v, output logic [7:0] w);
  import "DPI-C" function void f8(input int a [], output int b [4]);
  import "DPI-C" task t1(input int a);
  import "DPI-C" context task t2();
  import "DPI-C" cname = function int f9(int a);
  import "DPI-C" pure cname2 = function int f10(int a);
  import "DPI-C" function void f11(input byte b, shortint s, longint l, shortreal sr);
  import "DPI-C" function void f12(input bit b, input logic l, input bit [31:0] v);
  import "DPI-C" function void f13(input int a = 5);
endmodule

// lrm: 33.4 33.4.1 33.4.1.1 33.4.1.2 33.4.1.3 33.4.1.4 33.4.1.5 33.4.1.6 33.4.2 33.4.3
// expect: pass
module top; sub u (); sub2 v (); endmodule
module sub; endmodule
module sub2 #(parameter int P = 1) (); endmodule
config cfg1;
  design top;
  default liblist lib1 lib2;
  instance top.u use work.sub;
  cell sub use work.sub;
  instance top.v use #(.P(2));
  cell sub2 use lib1.sub2:config;
endconfig
config cfg2;
  localparam int X = 1;
  design work.top lib1.other;
  default liblist work;
endconfig : cfg2
config cfg3;
  design top;
  instance top.u liblist lib1;
  instance top.u.leaf use #(.P(1)) ;
endconfig
config cfg4 ;
  design top;
  default liblist;
endconfig

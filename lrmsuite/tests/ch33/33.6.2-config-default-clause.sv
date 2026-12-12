// lrm: 33.6.2
// expect: pass
module top; endmodule
config cfg;
  design top;
  default liblist lib1 lib2;
endconfig

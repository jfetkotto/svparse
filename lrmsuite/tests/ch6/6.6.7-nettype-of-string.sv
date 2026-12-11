// lrm: 6.6.7
// expect: error
// kind: semantic
// The data type of a nettype is 4-state integral, real, or an unpacked
// array or structure of these.
module m;
  nettype string snet;
endmodule

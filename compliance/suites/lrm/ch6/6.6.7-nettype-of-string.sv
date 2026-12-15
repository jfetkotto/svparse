// lrm: 6.6.7
// expect: error
// kind: semantic
// error-line: 8
// The data type of a nettype is integral (4-state or 2-state), real, or a
// fixed size unpacked array, struct or union of these. A string is none.
module m;
  nettype string snet;
endmodule

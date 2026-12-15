// lrm: 6.6.7
// expect: error
// kind: semantic
// error-line: 8
// Only a fixed size unpacked array is a valid nettype data type (6.6.7 d).
module m;
  typedef int d_t [];
  nettype d_t dnet;
endmodule

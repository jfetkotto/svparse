// lrm: 5.4
// expect: pass
// A one-line comment ends at the newline and may hold "/*"; a block comment
// may hold "//" and span lines.
module m;
  wire a; // a comment with /* inside it
  wire b; /* a block
  comment // with a slash pair and
  more text */ wire c;
  /**/ wire d; /***/ wire e;
  wire f /* inline */ ;
endmodule

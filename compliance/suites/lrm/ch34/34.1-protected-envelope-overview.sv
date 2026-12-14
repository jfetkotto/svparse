// lrm: 34.1 34.2
// expect: pass
// A protect begin/end pair marks source text for encryption; a tool that
// does not encrypt reads it as ordinary text.
module m;
`pragma protect begin
  logic secret;
`pragma protect end
endmodule

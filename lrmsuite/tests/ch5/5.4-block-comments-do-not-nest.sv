// lrm: 5.4
// expect: error
// kind: syntax
// error-line: 7
// A block comment ends at the first "*/", so the second one is left over.
module m;
  /* outer /* inner */ wire a; */
endmodule

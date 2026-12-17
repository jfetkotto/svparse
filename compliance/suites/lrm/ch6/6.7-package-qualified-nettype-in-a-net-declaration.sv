// lrm: 6.7
// expect: error
// kind: semantic
// error-line: 12
// The net type of a net declaration is a nettype_identifier, which a package
// scope does not qualify (the alias form of a nettype declaration may).
package p;
  nettype real rnet;
endpackage

module m;
  p::rnet #3 a;
endmodule

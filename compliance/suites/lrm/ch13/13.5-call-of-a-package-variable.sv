// lrm: 13.5 26.3
// expect: error
// kind: semantic
// error-line: 12
// p::v is a variable of the package p, not a task or function (Syntax 13-3:
// ps_or_hierarchical_tf_identifier names a tf_identifier after the package
// scope).
package p;
  int v;
endpackage
module m;
  initial p::v(1);
endmodule

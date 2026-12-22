// lrm: 13.5 25.3
// expect: error
// kind: semantic
// error-line: 11
// i.n is a variable of the interface connected to the port i (LRM 25.3), not
// a task or function (Syntax 13-3).
interface ifc;
  int n;
endinterface
module child (ifc i);
  initial i.n(1);
endmodule
module top;
  ifc u ();
  child c (u);
endmodule

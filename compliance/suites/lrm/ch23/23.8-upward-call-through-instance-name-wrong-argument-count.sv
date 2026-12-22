// lrm: 23.8 13.5
// expect: error
// kind: semantic
// error-line: 11
// o.t, found upward from child as scope_name.item_name (LRM 23.8), takes one
// argument and is given two.
module other;
  task automatic t(input int a); endtask
endmodule
module child;
  initial o.t(1, 2);
endmodule
module top;
  other o ();
  child c ();
endmodule

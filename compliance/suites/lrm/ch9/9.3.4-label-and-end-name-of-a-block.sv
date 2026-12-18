// lrm: 9.3.4
// expect: pass
// A label before begin may be repeated as the name after end.
module m;
  initial lbl_a: begin
  end : lbl_a
endmodule

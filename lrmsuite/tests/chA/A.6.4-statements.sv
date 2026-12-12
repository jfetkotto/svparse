// lrm: A.6.4
// expect: pass
// A statement may have a label and attributes; a null statement is a lone
// semicolon.
module m;
  int a;
  initial begin
    lbl: a = 1;
    (* full *) a = 2;
    ;
  end
endmodule

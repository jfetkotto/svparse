// lrm: 6.24.2
// expect: pass
module m;
  typedef enum { A, B, C } e_t;
  e_t e;
  int i = 1;
  initial begin
    if ($cast(e, i)) $display("ok");
    $cast(e, 2);
    if (!$cast(e, 7)) $display("not a member");
  end
endmodule

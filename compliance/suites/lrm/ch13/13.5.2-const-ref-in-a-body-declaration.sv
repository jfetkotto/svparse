// lrm: 13.5.2
// expect: pass
// "const ref" is a tf_port_direction (Annex A.2.7), so a subroutine written
// in the older style may declare such an argument in its body.
module m;
  int v;
  function automatic int f;
    const ref int a;
    return a + 1;
  endfunction
  task automatic t;
    const ref int b, c;
    $display(b, c);
  endtask
  initial begin
    v = f(v);
    t(v, v);
  end
endmodule

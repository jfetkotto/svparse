// lrm: 11.4.14, 11.4.14.3, 23.6
// expect: pass
module narrow #(parameter int N = 2) ();
  logic [N-1:0] d;
endmodule
module wide #(parameter int N = 8) ();
  logic [N-1:0] d;
endmodule
class user;
  logic [4:0] v;
  function void f();
    {>>{v}} = m.a.d;
    v = {>>{m.b.d}};
  endfunction
endclass
module m;
  narrow #(5) a ();
  wide #(5) b ();
  user h = new;
endmodule

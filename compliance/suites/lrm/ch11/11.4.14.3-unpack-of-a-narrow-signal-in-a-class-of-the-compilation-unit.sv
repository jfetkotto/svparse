// lrm: 11.4.14.3
// expect: error
// kind: semantic
// error-line: 11
module s #(parameter int N = 2) ();
  logic [3:0] d;
endmodule
class user;
  logic [4:0] v;
  function void f();
    {>>{v}} = m.a.d;
  endfunction
endclass
module m;
  s #(5) a ();
  user h = new;
endmodule

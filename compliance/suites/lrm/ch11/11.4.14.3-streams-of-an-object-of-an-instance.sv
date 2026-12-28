// lrm: 11.4.14, 11.4.14.3, 23.10
// expect: pass
module s #(parameter int N = 2) ();
  class base;
    logic [N-1:0] q;
  endclass
  class node extends base;
    base in = new;
  endclass
  node k = new;
  node a [2];
endmodule
interface bus #(parameter int N = 16) ();
  class node;
    logic [N-1:0] q;
  endclass
  node k = new;
endinterface
package p;
  class user;
    virtual bus #(5) b;
    logic [4:0] v;
    function void f();
      {>>{v}} = b.k.q;
      v = {<<{b.k.q}};
    endfunction
  endclass
endpackage
module r (bus j);
  logic [4:0] v;
  initial begin
    {>>{v}} = j.k.q;
    v = {>>{j.k.q}};
  end
endmodule
module m;
  s #(5) u ();
  bus #(5) b ();
  r t (b);
  p::user h = new;
  logic [4:0] v;
  initial begin
    {>>{v}} = u.k.q;
    {>>{v}} = u.k.in.q;
    v = {>>{u.a[1].q}};
  end
endmodule

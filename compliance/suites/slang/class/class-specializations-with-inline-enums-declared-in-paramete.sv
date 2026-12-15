
class foo #(int N = 2, type T = enum logic [N-1:0] { A, B }, type U = enum { C = N } [1:0]);
    static T t;
    static U u;
endclass

module m;
    foo f;
    foo #() g;
    foo #(2) h;
    foo #(3) i;
    initial begin
        $static_assert(type(f) == type(g));
        $static_assert(type(f) == type(h));
        $static_assert(type(f.t) == type(g.t));
        $static_assert(type(f.u) == type(h.u));
        $static_assert(type(f) != type(i));
        $static_assert($bits(i.t) == 3);
    end
endmodule

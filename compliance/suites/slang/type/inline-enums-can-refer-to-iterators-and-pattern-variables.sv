
typedef union tagged { int Valid; void Invalid; } maybe_t;

class C;
    rand int a[4];
    int b[3];
    constraint c1 {
        foreach (a[i])
            a[i] == b.sum() with (item + $bits(enum { A = $bits(i) + $bits(item) }) + A);
    }
endclass

module m;
    logic [3:0] x, y;
    covergroup cg @(x);
        cx: coverpoint x {
            bins b1[] = {[0:15]} with (item < $bits(enum logic [$bits(item):0] { B }));
            bins b2 = cx with (item > $bits(enum { E = $bits(item) }) - 32);
        }
        cy: coverpoint y;
        cr: cross cx, cy {
            bins c = binsof(cx) with (cx > $bits(enum { D = $bits(cy) }) - 32);
        }
    endgroup

    function automatic int f(maybe_t m1, maybe_t m2);
        int r;
        if (m1 matches tagged Valid .v &&& m2 matches tagged Valid .w &&&
            $bits(enum { G = $bits(v) + $bits(w) }) > 0)
            r = $bits(enum { H = $bits(v) }) + H;
        r += m1 matches tagged Valid .u &&& u > $bits(enum { I = $bits(u) }) - 40 ?
             $bits(enum { J = $bits(u) }) + J : 0;
        case (m1) matches
            tagged Valid .z &&& (z < $bits(enum { K = $bits(z) })): r += K;
            default:;
        endcase
        return r;
    endfunction
endmodule

module top;
    typedef union tagged { int Valid; void Invalid; } maybe_t;

    function automatic int f1();
        int q[$] = '{10, 20, 40, 50};
        int r[$];
        r = q.find(x) with (x > $bits(enum { C = $bits(x) }) + C - 34);
        return r.size();
    endfunction

    function automatic int f2(maybe_t m);
        if (m matches tagged Valid .v &&& v < $bits(enum logic [$bits(v):0] { E }))
            return v + E + 100;
        return 0;
    endfunction

    localparam int p1 = f1();
    localparam int p2 = f2(tagged Valid (5));
endmodule

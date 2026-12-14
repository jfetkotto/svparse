
typedef union tagged { int Valid; void Invalid; } maybe_t;
module m;
    int q[$];
    int r[$];
    function automatic int f(maybe_t m1);
        int x;
        // The right side of ?: can't see the pattern variable.
        x = m1 matches tagged Valid .v ? 1 : $bits(enum { A = $bits(v) });
        // Neither can the else branch of an if.
        if (m1 matches tagged Valid .w) x = 1;
        else x = $bits(enum { B = $bits(w) });
        // Values from a with clause don't leak out.
        r = q.find(it) with (it > $bits(enum { C = $bits(it) }));
        return x + C;
    endfunction
endmodule

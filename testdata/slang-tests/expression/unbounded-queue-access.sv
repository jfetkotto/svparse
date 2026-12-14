
module m;
    parameter int u = $;
    parameter v = $;
    parameter w = $+1;

    int q[$] = { 2, 4, 8 };
    int e, pos;
    initial begin
        e = q[$];
        q[$] = 1;
        q[$+1] = 2;
        q = q[1:$];
        q = q[0:$-1];
        q = { q[0:pos-1], e, q[pos:$] };
        q = { q[0:pos], e, q[pos+1:$] };
        q = q[2:$];
        q = q[1:$-1'b1];
        q = q[1:e != 0 ? $+1 : $-1];

        // These are disallowed.
        e = $;
        q[-$] = 1;
        e = u;
        e = v;
    end
endmodule

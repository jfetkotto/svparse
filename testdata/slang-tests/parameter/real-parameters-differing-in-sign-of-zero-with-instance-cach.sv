
typedef struct { int i; real r; } s_t;
typedef union { real r; longint i; } u_t;

function automatic u_t make_union(real r);
    u_t u;
    u.r = r;
    return u;
endfunction

module m;
    r #(0.0) r1();
    r #(-0.0) r2();

    sr #(0.0) sr1();
    sr #(-0.0) sr2();

    arr #('{1.0, 0.0}) arr1();
    arr #('{1.0, -0.0}) arr2();

    st #('{0, 0.0}) st1();
    st #('{0, -0.0}) st2();

    q #('{0.0}) q1();
    q #('{-0.0}) q2();

    aa #('{"k": 0.0}) aa1();
    aa #('{"k": -0.0}) aa2();

    aadef #('{default: 0.0}) aadef1();
    aadef #('{default: -0.0}) aadef2();

    un #(make_union(0.0)) un1();
    un #(make_union(-0.0)) un2();
endmodule

module r #(parameter real p = 1.0);
    if ($atan2(p, -1.0) < 0.0) begin : blk
        $info("Hello");
    end
endmodule

module sr #(parameter shortreal p = 1.0);
    if ($atan2(p, -1.0) < 0.0) begin : blk
        $info("Hello");
    end
endmodule

module arr #(parameter real p[2] = '{1.0, 1.0});
    if ($atan2(p[1], -1.0) < 0.0) begin : blk
        $info("Hello");
    end
endmodule

module st #(parameter s_t p = '{0, 1.0});
    if ($atan2(p.r, -1.0) < 0.0) begin : blk
        $info("Hello");
    end
endmodule

module q #(parameter real p[$] = '{1.0});
    if ($atan2(p[0], -1.0) < 0.0) begin : blk
        $info("Hello");
    end
endmodule

module aa #(parameter real p[string] = '{"k": 1.0});
    if ($atan2(p["k"], -1.0) < 0.0) begin : blk
        $info("Hello");
    end
endmodule

module aadef #(parameter real p[string] = '{default: 1.0});
    if ($atan2(p["missing"], -1.0) < 0.0) begin : blk
        $info("Hello");
    end
endmodule

module un #(parameter u_t p = make_union(1.0));
    if ($atan2(p.r, -1.0) < 0.0) begin : blk
        $info("Hello");
    end
endmodule

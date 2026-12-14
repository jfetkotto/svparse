
function automatic int f;
    return 1;
endfunction

module m;
    logic [3:0] a;
    int i, j;
    typedef int pair_t[2];
    logic c;

    always_comb begin
        c = (a inside {1, 2}) != (a inside {1, 2});
        c = pair_t'{i, j} != pair_t'{i, j};
        c = a == {8{1'b1}};
        c = a == (1 ? 5'd16 : 5'd0);

        // None of these warn.
        c = f() == f();
        c = (i++) == (i++);
        c = (a inside {1, 2}) != (a inside {1, 3});
    end
endmodule

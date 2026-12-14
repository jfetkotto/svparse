
module m;
    wire n = 1;
    initial begin : baz
        bit f;
        int a, b, c, d, e;
        real r;
        f = $countdrivers(m.n, a, b, c, d, e);
        $list;
        $list(m);
        $input("asdf");
        $key("asdf");
        $nokey;
        $reset;
        $reset(0, 1, 2);
        a = $reset_count;
        b = $reset_value;
        $save("SDF");
        $reset("SDF");
        $incsave("SDF");
        $scope(m.baz);
        r = $scale(m.n);
        $showscopes;
        $showscopes(1);
        $showvars;
        $showvars(a, b[0]);
    end

    logic [1:4] in_mem[100];
    wire i1, i2, i3, i4;
    assign {i1,i2,i3,i4} = $getpattern(in_mem[n]);

    initial begin
        $sreadmemb(in_mem, 0, 1, "SDF");
        $sreadmemh(in_mem, 0, 1, "SDF", "BAZ");
    end

    var v;
    initial begin
        bit b;
        b = $countdrivers(v);
        $list(m.n);
        $showvars(v + 1);
        $sreadmemh(in_mem, 0, 1, "SDF", in_mem);
    end
endmodule

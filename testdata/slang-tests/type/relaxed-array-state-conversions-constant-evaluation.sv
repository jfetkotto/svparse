
module m;
    function automatic bit [3:0] fixed_conv(int i);
        logic [3:0] l[2] = '{4'b1x01, 4'b0z11};
        bit [3:0] b[2];
        b = l;
        return b[i];
    endfunction

    function automatic bit [3:0] queue_conv(int i);
        logic [3:0] l[2] = '{4'b1x01, 4'b0z11};
        bit [3:0] q[$];
        q = l;
        return q[i];
    endfunction

    function automatic logic [3:0] to_four_state(int i);
        bit [3:0] b[] = '{4'h5, 4'ha};
        logic [3:0] l[2];
        l = b;
        return l[i];
    endfunction

    function automatic bit [3:0] nested_conv(int i, int j);
        logic [3:0] l[2][2] = '{'{4'hx, 4'h1}, '{4'b10z1, 4'h3}};
        bit [3:0] b[2][2];
        b = l;
        return b[i][j];
    endfunction

    function automatic bit [3:0] assoc_conv(int i);
        logic [3:0] l[int];
        bit [3:0] b[int];
        l[3] = 4'bx1x1;
        l[7] = 4'h7;
        b = l;
        return b[i];
    endfunction

    localparam bit [3:0] f0 = fixed_conv(0);
    localparam bit [3:0] f1 = fixed_conv(1);
    localparam bit [3:0] q0 = queue_conv(0);
    localparam bit [3:0] q1 = queue_conv(1);
    localparam logic [3:0] t1 = to_four_state(1);
    localparam bit [3:0] n00 = nested_conv(0, 0);
    localparam bit [3:0] n10 = nested_conv(1, 0);
    localparam bit [3:0] n11 = nested_conv(1, 1);
    localparam bit [3:0] a3 = assoc_conv(3);
    localparam bit [3:0] a7 = assoc_conv(7);
endmodule

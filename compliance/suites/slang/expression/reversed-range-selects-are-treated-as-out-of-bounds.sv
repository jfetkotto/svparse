
module m(input logic [1:0] d, output logic [1:0] y);
    always_comb begin
        y = d;
        if (1'b1) y = d[0:1];
        if (1'b0) y = d[0:1];
        y[0:1] = d;
    end

    logic [3:0][1:0] arr[2];
    int i;
    always_comb arr[0][i][0:1] = '0;

    logic [1:0] z;
    assign z = 1'b0 ? d[0:1] : d;

    function automatic logic [7:0] f1;
        logic [3:0] v = 4'b1010;
        logic [1:0] w;
        w = v[1:2];
        return {v, 2'b00, w};
    endfunction

    function automatic logic [3:0] f2;
        logic [3:0] v = 4'b1010;
        v[1:2] = 2'b01;
        return v;
    endfunction

    function automatic int f3;
        int a[] = '{1, 2, 3};
        int b[2] = '{4, 5};
        b = a[1:0];
        return b[0] + b[1];
    endfunction

    function automatic int f4;
        int a[0:3] = '{1, 2, 3, 4};
        int b[2] = '{4, 5};
        b = a[2:1];
        a[2:1] = '{7, 8};
        return b[0] + b[1] + a[1] + a[2];
    endfunction

    localparam p1 = f1();
    localparam p2 = f2();
    localparam p3 = f3();
    localparam p4 = f4();
endmodule

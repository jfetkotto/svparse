
module m;
    int i;
    logic l[3];
    wire [2:0] w;

    wire struct packed { logic a; logic b; } st;

    nettype int nt;
    nt x;

    initial begin
        automatic int q;
        assign l[0] = 1;
        deassign {i, l[0]};
        force {w[1], i[1]} = 1;
        release i[1];
        force {w[1], x[0]} = 1;
        force x = 1;
        release x;
        assign q = 1;
        force st.a = 1;
    end
endmodule

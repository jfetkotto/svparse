
module m;
    logic [7:0] x;
    logic signed [7:0] sx;
    byte arr[4];
    logic [3:0][7:0] pk;
    struct packed { logic [2:0] f; logic [4:0] g; } s;
    int i;
    logic c;

    always_comb begin
        c = x[3:0] < 16;
        c = x[i] == 2;
        c = arr[i] < 200;
        c = pk[1] < 256;
        c = s.f == 8;

        // None of these warn.
        c = sx[3:0] == 15;
        c = x[i+:2] < 3;
        c = arr[i] < 127;
    end
endmodule

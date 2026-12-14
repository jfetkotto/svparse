
module m;
    logic [3:0] a, b;
    byte sb;
    logic [7:0] x;
    logic c;
    typedef enum logic [1:0] {IDLE, RUN, DONE} state_t;
    state_t s;

    always_comb begin
        c = a == 20;
        c = 16 > a;
        c = sb < 200;
        c = a > -1;
        c = (x & 8'h0F) < 16;
        c = a + b < 32;
        c = s != 5;
        c = (a < b) == 2;
        c = {4'b0, a} < 16;
    end
endmodule


module m;
    sequence s;
        1;
    endsequence

    wire clk;
    event ev;
    property p;
        bit a;
        @(posedge clk) accept_on (a || s.matched) 1;
    endproperty

    property p2;
        @(posedge clk) reject_on (s.triggered) sync_accept_on (ev.triggered) 1;
    endproperty

    property p3;
        @(posedge clk) disable iff (s.triggered) 1;
    endproperty
endmodule

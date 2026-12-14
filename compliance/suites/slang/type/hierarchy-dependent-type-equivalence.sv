
    interface iface #(parameter int WIDTH = 1)();
        typedef struct packed {
            bit [3:0] op;
        } t;
        t [WIDTH-1:0] ready;
    endinterface

    module top();
        iface #(.WIDTH(1)) if1();
        iface #(.WIDTH(2)) if2();
    endmodule

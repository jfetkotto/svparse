
module top;
    localparam bit [4:0][7:0] A = {
        6'd2,
        6'd4,
        6'd9,
        6'd24,
        6'd24
    };

    localparam bit [4:0][7:0] B = {
        8'd2,
        8'd4,
        8'd9,
        8'd24,
        8'd24
    };

    logic [4:0][7:0] b;

    always_comb begin
        b = {
            6'd2,
            6'd4,
            6'd9,
            6'd24,
            6'd24
        };

        b = {
            8'd2,
            8'd4,
            8'd9,
            8'd24,
            8'd24
        };
    end
endmodule

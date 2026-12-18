
typedef enum logic [1:0] {A, B, C} e_t;
module m(input clk, input e_t e, input logic [3:0] a);
    assert property (@(posedge clk)
        case (a) 4'd1, 4'd2: 1; 4'd1: 1; 4'b1x00: 1; default: clk; endcase);
    assert property (@(posedge clk) case (e) A: 1; default: clk; endcase);
    assert property (@(posedge clk) case (e) A, B: 1; C: clk; default: clk; endcase);

    property p(x);
        case (x) A, B: 1; default: clk; endcase
    endproperty
    assert property (@(posedge clk) p(e));
endmodule

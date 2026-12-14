
class C; endclass
module m(input clk, input logic [3:0] a, input real r, input string s);
    C c;
    event ev;
    int arr[2];
    assert property (@(posedge clk) case (a) 4'd1, 5'd17: 1; default: clk; endcase);
    assert property (@(posedge clk) case (a) ev: 1; endcase);
    assert property (@(posedge clk) case (a) arr: 1; endcase);
    assert property (@(posedge clk) case (c) null: 1; endcase);
    assert property (@(posedge clk) case (r) 1.5, 2: 1; default: clk; endcase);
    assert property (@(posedge clk) case (s) "hi": 1; default: clk; endcase);
    assume property (@(posedge clk) case (a dist {0:=1, 1:=2}) 1: 1; default: clk; endcase);
    assume property (@(posedge clk) case (clk) a dist {0:=1}, 1'b1: 1; default: clk; endcase);
endmodule

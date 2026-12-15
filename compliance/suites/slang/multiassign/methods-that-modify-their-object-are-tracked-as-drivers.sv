
module m(input logic clk);
    int q[$];
    string s;
    always_ff @(posedge clk) q.push_back(1);
    initial void'(q.pop_front());

    assign s = "abc";
    initial s.putc(0, "x");
endmodule


module m;
    bit clk;
    bit [2:0] p1;
    bit signed [2:0] p2;
    logic [2:0] p3;
    typedef enum bit [1:0] { A, B, C } e_t;
    e_t e;

    covergroup g1(input int n) @(posedge clk);
        coverpoint p1 {
            bins b1 = { 1, [2:5], [6:10]};
            bins b2 = {-1, [1:10], 15};
            bins ok = {[0:$], n, [n:7]};
        }
        coverpoint p2 {
            bins b3 = { 1, [2:5], [6:10]};
            bins b4 = {-1, [1:10], 15};
        }
        coverpoint p3 {
            bins x1 = {3'b1x0};
            bins x2 = {[3'bz01 : 3'd5]};
            wildcard bins w = {3'b1x0};
            bins t = (1 => 9);
        }
        coverpoint e {
            bins e1 = {A, C};
            bins e2 = {5};
        }
    endgroup
endmodule

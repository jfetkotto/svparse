
class Tree #(int DEPTH = 3);
    Tree #(DEPTH-1) child;
endclass

module top;
    Tree #(2) t;
endmodule

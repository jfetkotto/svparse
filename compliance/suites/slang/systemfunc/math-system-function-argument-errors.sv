
module m;
    initial begin
        void'($clog2());
        void'($clog2(3.14));
        void'($countbits());
        void'($countbits(3.14, 1));
        void'($countbits(4, 3.14));
        void'($countones());
        void'($countones(3.14));
        void'($onehot(3.14));
    end
endmodule

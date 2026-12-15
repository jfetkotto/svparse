
interface PBus1 #(parameter WIDTH=8);
        logic req, grant;
        logic [WIDTH-1:0] addr, data;
        modport phy(input addr, ref data);
endinterface

module top;
        PBus1 #(16) p16();
        virtual PBus1 #(16) v16;

        initial begin
                if (p16 == v16) begin end
                if (v16 == p16) begin end
                if (v16 == v16) begin end
        end
endmodule


interface PBus1 #(parameter WIDTH=8);
        logic req, grant;
        logic [WIDTH-1:0] addr, data;
        modport phy(input addr, ref data);
endinterface

interface PBus2 #(parameter WIDTH=8);
        logic req, grant;
        logic [WIDTH-1:0] addr, data;
        modport phy(input addr, ref data);
endinterface

module top;
        virtual PBus1 #(16) v16;
        virtual PBus2 #(16) v26;
        PBus1 #(16) p16();
        initial begin
                if (p16 == v26) begin end
                if (v16 == v26) begin end
        end
endmodule


interface SBus;
    logic req, grant;
    logic [7:0] addr, data;
endinterface

class SBusTransactor;
    virtual SBus bus;

    function new( virtual SBus s );
        bus = s;
    endfunction

    task request();
        bus.req <= 1'b1;
    endtask

    task wait_for_bus();
        @(posedge bus.grant);
    endtask
endclass

module devA( SBus s ); endmodule
module devB( SBus s ); endmodule

module top;
    SBus s[1:4] ();
    devA a1( s[1] );
    devB b1( s[2] );
    devA a2( s[3] );
    devB b2( s[4] );

    initial begin
        SBusTransactor t[1:4];
        t[1] = new( s[1] );
        t[2] = new( s[2] );
        t[3] = new( s[3] );
        t[4] = new( s[4] );
    end
endmodule

interface PBus #(parameter WIDTH=8);
    logic req, grant;
    logic [WIDTH-1:0] addr, data;
    modport phy(input addr, ref data);
endinterface

module top2;
    PBus #(16) p16();
    PBus #(32) p32();
    virtual PBus v8;
    virtual PBus #(35) v35;
    virtual PBus #(16) v16;
    virtual PBus #(16).phy v16_phy;
    virtual PBus #(32) v32;
    virtual PBus #(32).phy v32_phy;
    initial begin
        v16 = p16;
        v32 = p32;
        v16 = p32; // illegal - parameter values don't match
        v16 = v32; // illegal - parameter values don't match
        v16_phy = v16;
        v16 = v16_phy; // illegal assignment from selected modport to
                       // no selected modport
        v32_phy = p32;
        v32 = p32.phy; // illegal assignment from selected modport to
                       // no selected modport
    end
endmodule


interface HasAck;
    logic req;
    logic ack;
endinterface

interface NoAck;
    logic req;
endinterface

module Reader (interface a[2]);
    initial $display("%b", a[0].ack);
endmodule

module top;
    HasAck has_ack [2] ();
    NoAck no_ack [2] ();

    Reader on_has_ack (.a(has_ack));
    Reader on_no_ack (.a(no_ack));
endmodule

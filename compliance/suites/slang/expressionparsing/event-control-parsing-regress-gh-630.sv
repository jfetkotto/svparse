
module t;
event e;
wire w;

// Named event, no parentheses, no delay, works
always @e
 begin
 end

// Named event, parentheses, delay, works
always @(e)
 #1
 begin
 end

// named event, no parenthesis, delay, doesn't work
always @e
 #1
 begin
 end

// wire, no parenthesis, delay, doesn't work
always @w
 #1
 begin
 end

endmodule

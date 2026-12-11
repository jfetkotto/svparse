// lrm: 22.14 22.14.1 22.14.2 22.14.3 22.14.5 22.14.9
// expect: pass
`begin_keywords "1364-1995"
module a; reg logic_v; wire [3:0] w; endmodule
`end_keywords
`begin_keywords "1364-2001"
module b; reg [3:0] r; endmodule
`end_keywords
`begin_keywords "1364-2005"
module c; reg r; endmodule
`end_keywords
`begin_keywords "1800-2005"
module d; logic l; endmodule
`end_keywords
`begin_keywords "1800-2009"
module e; logic l; endmodule
`end_keywords
`begin_keywords "1800-2012"
module f; logic l; endmodule
`end_keywords
`begin_keywords "1800-2017"
module g; logic l; endmodule
`end_keywords
`begin_keywords "1800-2023"
module h; logic l; endmodule
`end_keywords

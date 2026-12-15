
`define Q(x) x
`define Q2 `Q(`Q2)
`Q2

`define Q3(y) `Q(`Q3(y))
`Q3(1)

`define D(x=`Q4) x
`define Q4 `D()
`Q4

`define max(a,b) ((a) > (b) ? (a) : (b))
`define M `max(`max(1,2),3)
`max(`max(4,2),3) `M

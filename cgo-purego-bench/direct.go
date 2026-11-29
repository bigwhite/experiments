package main

func goAbs(v int32) int32 {
    if v < 0 {
        return -v
    }
    return v
}

func goSumAbs(vals []int32) int32 {
    var sum int32

    for _, v := range vals {
        if v < 0 {
            sum -= v
        } else {
            sum += v
        }
    }

    return sum
}

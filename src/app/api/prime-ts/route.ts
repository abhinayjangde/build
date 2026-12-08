export async function GET(request: Request) {
  const n = new URL(request.url).searchParams.get('n')
  console.log(`Received request to check if ${n} is prime.`)
  if (n === null || !/^[+-]?\d+$/.test(n)) {
    return Response.json(
      { error: 'query parameter n must be an integer' },
      { status: 400 },
    )
  }

  const number = Number(n)
  if (!Number.isSafeInteger(number)) {
    return Response.json(
      { error: 'query parameter n must be a safe integer' },
      { status: 400 },
    )
  }

  const start = performance.now()
  const result = isPrime(number)
  const runtime = `${(performance.now() - start).toFixed(3)}ms`

  return Response.json({
    runtime,
    n,
    result: String(result),
  })
}

function isPrime(n: number): boolean {
  if (n < 2) {
    return false
  }
  if (n % 2 === 0) {
    return n === 2
  }
  for (let divisor = 3; divisor <= n / divisor; divisor += 2) {
    if (n % divisor === 0) {
      return false
    }
  }
  return true
}
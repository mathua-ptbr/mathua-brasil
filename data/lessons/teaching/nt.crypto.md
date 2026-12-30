# Criptografia: O Algoritmo RSA

**RSA** (Rivest–Shamir–Adleman) é um criptossistema de chave pública que usa teoria dos números para proteger a comunicação.

## Geração de Chaves

1. Escolha dois primos grandes e distintos $p$ e $q$.
2. Calcule $n = pq$ e $\phi(n) = (p-1)(q-1)$.
3. Escolha $e$ tal que $1 < e < \phi(n)$ e $\gcd(e, \phi(n)) = 1$.
4. Calcule $d \equiv e^{-1} \pmod{\phi(n)}$ (o inverso modular).
5. **Chave pública:** $(n, e)$. **Chave privada:** $d$.

## Criptografia

Para enviar uma mensagem $m$ (como um inteiro com $0 \le m < n$):
$$c \equiv m^e \pmod{n}$$

## Descriptografia

Para recuperar $m$ a partir de $c$:
$$m \equiv c^d \pmod{n}$$

## Por que funciona

Pelo teorema de Euler, $m^{\phi(n)} \equiv 1 \pmod{n}$ para $\gcd(m, n) = 1$.
Como $ed \equiv 1 \pmod{\phi(n)}$, temos $ed = 1 + k\phi(n)$, logo:
$$c^d \equiv (m^e)^d = m^{ed} = m^{1 + k\phi(n)} = m \cdot (m^{\phi(n)})^k \equiv m \cdot 1^k = m \pmod{n}$$

## Segurança

A segurança do RSA depende da dificuldade de fatorar $n$ para recuperar $p$ e $q$. Com primos suficientemente grandes (por exemplo, $n$ de 2048 bits), a fatoração é computacionalmente inviável.

**Exemplo simples:** Sejam $p = 5$, $q = 11$.
$n = 55$, $\phi(55) = 40$.
Escolha $e = 3$ (já que $\gcd(3, 40) = 1$).
$d \equiv 3^{-1} \pmod{40} = 27$ (já que $3 \times 27 = 81 \equiv 1 \pmod{40}$).
Criptografe $m = 7$: $c = 7^3 = 343 \equiv 13 \pmod{55}$.
Descriptografe $c = 13$: $m = 13^{27} \pmod{55} = 7$.

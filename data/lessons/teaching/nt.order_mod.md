# Ordem Módulo n

**Ordem:** Para \(a\) coprimo com \(m\), a ordem \(\operatorname{ord}_m(a)\) é o menor \(k\) maior que 0 tal que \(a^k = 1\) mod \(m\). Ela sempre divide \(\varphi(m)\), e \(p - 1\) quando \(m = p\) é primo.

## Resolvido: ordem de 2 módulo 7

Eleve 2 até que 1 apareça módulo 7:
1. \(2^1 = 2\) e \(2^2 = 4\).
2. \(2^3 = 8 = 1\) mod 7, e nenhum expoente positivo menor funciona.
3. Logo a ordem é 3, que divide \(\varphi(7) = 6\).

Assim, as potências se repetem em ciclo 2, 4, 1 com período 3: a ordem é o comprimento do ciclo.

## Resolvido: ordem de 3 módulo 7

Mesmo módulo, nova base:
1. \(3^1 = 3\), \(3^2 = 9 = 2\) mod 7, \(3^3 = 6\) mod 7.
2. Continue: \(3^4 = 4\), \(3^5 = 5\), \(3^6 = 1\) mod 7, o primeiro retorno a 1.
3. Logo a ordem é 6, o \(\varphi(7)\) completo: a base 3 gera tudo.

Assim, 3 é uma raiz primitiva módulo 7, enquanto 2 não é: a ordem mede quanto do grupo um elemento enxerga.

## Resolvido: testando divisores de phi

Para \(a = 2\), \(m = 9\): \(\varphi(9) = 6\), então a ordem divide 6; teste seus divisores 1, 2, 3, 6:
1. \(2^1 = 2\), \(2^2 = 4\), \(2^3 = 8\): nenhum é 1 mod 9.
2. \(2^6 = 64 = 1\) mod 9, já que 63 é múltiplo de 9.
3. Logo a ordem é 6, sem nenhum candidato menor sobrevivendo.

Assim, apenas os divisores de \(\varphi(m)\) precisam ser testados: a ordem é o primeiro divisor que retorna 1.

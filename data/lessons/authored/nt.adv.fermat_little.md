# Pequeno teorema de Fermat

O pequeno teorema de Fermat é a identidade fundamental da aritmética modular.

## Enunciado

**Teorema.** Seja \(p\) primo e seja \(a\) um número inteiro não divisível por \(p\). Então

\[
a^{p-1} \equiv 1 \pmod{p}.
\]

De forma equivalente, sem exceção para \(a\): \(a^{p} \equiv a \pmod{p}\).

## Exemplo resolvido

Uma verificação rápida: tome \(p = 5\) e \(a=2\). Então \(2^4 = 16 = 3\cdot 5 + 1\), logo de fato \(16 \equiv 1 \pmod 5\).

## Esboço da demonstração

A demonstração padrão multiplica as classes residuais não nulas \(1, 2, \dots, p-1\) por \(a\). Módulo \(p\), isso apenas as permuta (dois produtos quaisquer não coincidem, e nenhum resulta em zero porque \(p\nmid a\)). Multiplicando as duas descrições do mesmo produto, obtém-se \(a^{p-1}\cdot(p-1)! \equiv (p-1)!\), e cancelando \((p-1)!\), o que é legítimo pois é coprimo com \(p\), resta o teorema.

## Aplicações

O teorema permite colapsar expoentes enormes: para encontrar \(3^{100} \bmod 7\), escreva \(100 = 6\cdot 16 + 4\); então \(3^6 \equiv 1\) dá \(3^{100} \equiv 3^4 = 81 \equiv 4 \pmod 7\). Ele também fundamenta testes de primalidade e, por meio da generalização de Euler, o criptossistema RSA.

# Grupos Cíclicos

**Grupo cíclico:** Um grupo $G$ é cíclico se algum elemento $g$ o gera: todo elemento é uma potência $g^n$. Então $G$ é determinado a menos de isomorfismo apenas pela sua ordem.

## Resolvido: U(5) é gerado por 2

Verifique as potências de 2 módulo 5:
1. $2^1 = 2$, $2^2 = 4$, $2^3 = 8 = 3$, $2^4 = 6 = 1$ mod 5.
2. Todos os quatro resíduos não nulos aparecem: $\{1, 2, 3, 4\}$.
3. Logo 2 gera $U(5)$, que é cíclico de ordem 4.

Assim, exibir um elemento cujas potências esgotam o grupo prova a ciclicidade.

## Resolvido: V_4 não é cíclico

Teste cada elemento não identidade do grupo de Klein:
1. Todo elemento não identidade tem ordem 2: $a^2 = b^2 = (ab)^2 = e$.
2. As potências de qualquer elemento fornecem no máximo $\{e, a\}$, nunca todos os quatro.
3. Nenhum elemento gera $V_4$, portanto ele não é cíclico.

Assim, o obstáculo é a ordem baixa uniforme: nada alcança longe o suficiente para cobrir o grupo.

## Ordens em grupos cíclicos

Em um grupo cíclico de ordem $n$, o elemento $g^k$ tem ordem $n / \gcd(n,k)$. Portanto $Z_{12}$ tem $\phi(12) = 4$ geradores, e todo subgrupo é cíclico, os subgrupos herdam a estrutura de um único gerador.

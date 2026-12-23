# Princípio da casa dos pombos

**Princípio da casa dos pombos:** Se $n$ pombos entram em $k$ casas e $n>k$, alguma casa contém pelo menos $\lceil n/k\rceil$ pombos. O caso básico de $k+1$ pombos em $k$ casas força uma colisão de pelo menos 2.

## Resolvido: 13 pessoas, 12 meses

Coloque 13 aniversários em 12 casas-mês:
1. Com 12 pessoas ou menos, cada mês poderia conter no máximo um aniversário.
2. A 13ª pessoa cai em um mês já ocupado, então algum mês contém pelo menos 2.
3. O teto confirma isso: $\lceil13/12\rceil=2$.

Assim, quaisquer 13 pessoas contêm duas que compartilham o mês de nascimento, e igualmente $n+1$ inteiros contêm dois com o mesmo resto módulo $n$.

## Resolvido: 30 estudantes, 4 notas

Limite o maior grupo de notas entre 30 estudantes e 4 notas possíveis:
1. Se cada nota tivesse no máximo 7 estudantes, a turma teria no máximo $4\cdot7=28<30$.
2. Logo, alguma nota tem pelo menos 8, e $\lceil30/4\rceil=\lceil7,5\rceil=8$ é o limite exato.
3. O limite é justo: 29 estudantes podem se dividir em 8, 7, 7, 7 sem nenhuma nota acima de 8.

Portanto, $\lceil n/k\rceil$ é a melhor garantia que se pode obter apenas com as contagens.

## Resolvido: 5 pontos em um quadrado unitário

Force dois pontos próximos entre 5 em um quadrado $1\times1$:
1. Corte o quadrado em 4 quadrados menores de lado $1/2$.
2. Com 5 pontos e 4 quadrados menores, algum quadrado contém pelo menos 2 pontos.
3. Dois pontos em um mesmo quadrado estão no máximo a uma diagonal de distância: $\sqrt2/2$.

Assim, a geometria somada à contagem garante um par a uma distância de no máximo $\sqrt2/2$, e a partição é todo o truque.

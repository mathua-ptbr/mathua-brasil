# Sequências Exatas

**Sequência exata:** Uma cadeia $\cdots \to A \to B \to C \to \cdots$ em que a imagem é igual ao núcleo em cada passo: tudo o que chega continua, nada a mais. A sequência exata curta $0 \to A \to B \to C \to 0$ diz que $A$ é injetada, $C$ é o conúcleo, e $|B| = |A|\cdot|C|$ para grupos finitos.

## Resolvido: 0 → Z --2→ Z → Z/2 → 0

Verifique a exatidão em cada junção:
1. No primeiro $\mathbb Z$: o núcleo de $\times 2$ é 0, coincidindo com a imagem de $0 \to \mathbb Z$.
2. No segundo $\mathbb Z$: a imagem de $\times 2$ é $2\mathbb Z$; o núcleo da projeção é o conjunto dos pares $2\mathbb Z$. Coincidem.
3. Em $\mathbb Z/2$: a projeção é sobrejetora, o núcleo de $\mathbb Z/2 \to 0$ é tudo. Coincidem.

Assim, a exatidão é composta de três verificações locais: núcleos iguais às imagens que chegam, junção por junção.

## Resolvido: as ordens se multiplicam

Para $0 \to A \to B \to C \to 0$ com $|A| = 2$, $|C| = 3$:
1. $A$ é injetada: 2 elementos distintos chegam a $B$.
2. $C \cong B/\mathrm{im}(A)$: cada classe lateral tem $|A| = 2$ elementos, com $|C| = 3$ classes laterais.
3. Logo $|B| = 2 \cdot 3 = 6$: a ordem do termo do meio é forçada pelas extremidades.

Assim, sequências exatas curtas transformam $B$ em $|A|$ cópias de $C$, e a contagem faz o resto.

## Cisão

Se a sequência cinde, $B \cong A \oplus C$: a extensão é trivial. Extensões que não cindem (como $Z_4$ sobre $0 \to Z_2 \to Z_4 \to Z_2 \to 0$) são onde a teoria mostra sua força.

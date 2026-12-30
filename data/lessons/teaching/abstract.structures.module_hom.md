# Homomorfismos de Módulos

**Homomorfismo de módulos:** Sejam $M$ e $N$ módulos sobre o mesmo anel $R$. Uma função $f: M \to N$ é um homomorfismo de $R$-módulos se $f(x + y) = f(x) + f(y)$ e $f(rx) = r f(x)$ para todos $x, y \in M$ e todo $r \in R$.

## Aplicações que preservam a adição e a multiplicação por escalar

A primeira condição faz de $f$ um homomorfismo dos grupos aditivos, e a segunda faz com que ele respeite a ação do anel. O escalar $r$ não é um argumento de $f$, portanto aparece inalterado no lado direito da equação. Um homomorfismo de módulos bijetor é um isomorfismo, e sua inversa é automaticamente um homomorfismo de módulos também.

## Núcleos, imagens e injetividade

O núcleo $\{x : f(x) = 0\}$ é um submódulo do domínio, e a imagem é um submódulo do contradomínio. Como $f(x) = f(y)$ exatamente quando $f(x - y) = 0$, a aplicação é injetora precisamente quando seu núcleo é $\{0\}$. O primeiro teorema do isomorfismo fornece então $M/\ker f \cong \operatorname{im} f$ como módulos.

## Resolvido: homomorfismos de Z_2 em Z_4

Como $Z$-módulos, esses são grupos abelianos, e um homomorfismo fica determinado pela imagem da classe de 1.

1. Em $Z_2$ temos $2 \cdot 1 = 0$, então a imagem $a$ deve satisfazer $2a = 0$ em $Z_4$.
2. As soluções são $a = 0$ e $a = 2$.
3. Portanto, existem exatamente dois homomorfismos de $Z$-módulos de $Z_2$ em $Z_4$.

A contagem é o tamanho do anulador de 2 em $Z_4$, que é o subgrupo $\{0, 2\}$.

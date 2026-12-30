# Teorema de Löwenheim-Skolem

Cantor provou que os números reais e o conjunto das partes de $\mathbb{N}$ são não enumeráveis, então se poderia esperar que uma teoria de primeira ordem da análise real ou da teoria dos conjuntos forçasse todos os seus modelos a serem não enumeráveis. O teorema de Löwenheim-Skolem revela uma limitação marcante da expressividade de primeira ordem: qualquer teoria de primeira ordem em uma linguagem enumerável com um modelo infinito tem modelos de *toda* cardinalidade infinita, tanto enumerável quanto não enumerável arbitrariamente grande. Assim, a lógica de primeira ordem não consegue fixar a cardinalidade de uma estrutura infinita.

## Funções de Skolem e o teste de Tarski-Vaught

Para recortar uma pequena subestrutura elementar $\mathcal{A} \preceq \mathcal{M}$ de uma estrutura grande $\mathcal{M}$, devemos garantir que toda fórmula existencial $\exists y\,\varphi(\bar{a}, y)$ verdadeira em $\mathcal{M}$ com parâmetros $\bar{a} \in A$ já tenha uma testemunha dentro de $A$. O **teste de Tarski-Vaught** afirma que essa condição de testemunha é necessária e suficiente para que $A \subseteq M$ forme uma subestrutura elementar. Usando o Axioma da Escolha, escolhemos para cada fórmula $\varphi(x_1, \dots, x_n, y)$ uma **função de Skolem** $h_\varphi \colon M^n \to M$ que retorna uma testemunha $y$ sempre que uma existe; fechar um conjunto semente $X \subseteq M$ sob todas as funções de Skolem produz o **fecho de Skolem** $\mathrm{SH}(X) \preceq \mathcal{M}$.

## Teorema de Löwenheim-Skolem descendente e cotas de cardinalidade

Fechar um conjunto $X \subseteq M$ sob $|\mathcal{L}| + \aleph_0$ funções de Skolem finitárias prossegue em $\omega$ etapas: $X_0 = X$, e $X_{k+1}$ acrescenta todas as imagens $h_\varphi(\bar{a})$ para $\bar{a} \in X_k^n$. Em um passo de fechamento finito de brinquedo com $r$ funções unárias aplicadas a $s$ sementes, cada etapa acrescenta no máximo $r \cdot s$ elementos; no caso transfinito, $|X_k| \le \max(|X|, |\mathcal{L}|, \aleph_0)$ para todo $k < \omega$, de modo que a união $A = \bigcup_{k < \omega} X_k$ satisfaz $|A| \le \max(|X|, |\mathcal{L}|, \aleph_0)$. Quando $\mathcal{L}$ é enumerável e $X$ é enumerável, $A$ é enumerável — mesmo que $\mathcal{M}$ fosse $(\mathbb{R}, +, \cdot, <)$ ou um modelo de ZFC!

## Teorema de Löwenheim-Skolem ascendente e o paradoxo de Skolem

Reciprocamente, se $\mathcal{M}$ é uma $\mathcal{L}$-estrutura infinita e $\kappa \ge \max(|M|, |\mathcal{L}|, \aleph_0)$, acrescentar $\kappa$ constantes novas $\{c_\alpha : \alpha < \kappa\}$ e os axiomas de distinção $\{c_\alpha \neq c_\beta : \alpha < \beta < \kappa\}$ ao diagrama elementar $\mathrm{ElDiag}(\mathcal{M})$ é finitamente satisfatível em $\mathcal{M}$ (já que $M$ é infinito). A compacidade fornece uma extensão elementar $\mathcal{N} \succeq \mathcal{M}$ de tamanho pelo menos $\kappa$, e o Löwenheim-Skolem descendente a reduz ao tamanho *exatamente* $\kappa$. Aplicar o Löwenheim-Skolem descendente a ZFC produz um modelo enumerável de ZFC, embora ZFC prove que $\mathbb{R}$ é não enumerável — o **paradoxo de Skolem**, resolvido ao reconhecer que "não enumerável dentro de $M$" significa apenas que não existe bijeção $\mathbb{N}^M \to \mathbb{R}^M$ *como elemento de $M$*.

## Definição

Seja $\mathcal{M}$ uma $\mathcal{L}$-estrutura e $A \subseteq M$ um subconjunto não vazio.
1. $A$ é uma **subestrutura elementar** de $\mathcal{M}$ ($\mathcal{A} \preceq \mathcal{M}$) se, e somente se, para toda $\mathcal{L}$-fórmula $\varphi(x_1, \dots, x_n)$ e toda tupla $\bar{a} \in A^n$, $\mathcal{A} \models \varphi(\bar{a}) \iff \mathcal{M} \models \varphi(\bar{a})$.
2. Uma **função de Skolem** para $\varphi(\bar{x}, y)$ em $\mathcal{M}$ é uma aplicação $h_\varphi \colon M^n \to M$ tal que, para todo $\bar{a} \in M^n$, se $\mathcal{M} \models \exists y\,\varphi(\bar{a}, y)$, então $\mathcal{M} \models \varphi(\bar{a}, h_\varphi(\bar{a}))$.

## Teorema

**Teoremas de Löwenheim-Skolem descendente e ascendente.** Seja $\mathcal{L}$ uma linguagem de primeira ordem e $\mathcal{M}$ uma $\mathcal{L}$-estrutura infinita.
1. *(Descendente)* Para todo subconjunto $X \subseteq M$ e todo cardinal $\kappa$ com $\max(|X|, |\mathcal{L}|, \aleph_0) \le \kappa \le |M|$, existe $\mathcal{A} \preceq \mathcal{M}$ com $X \subseteq A$ e $|A| = \kappa$.
2. *(Ascendente)* Para todo cardinal $\kappa \ge \max(|M|, |\mathcal{L}|, \aleph_0)$, existe uma extensão elementar $\mathcal{N} \succeq \mathcal{M}$ com $|N| = \kappa$.

## Demonstração

Para (1), amplie $X$ dentro de $M$ até um subconjunto $A_0$ de cardinalidade $\kappa$ (possível pois $|X| \le \kappa \le |M|$). Usando o Axioma da Escolha, selecione uma função de Skolem $h_\varphi \colon M^n \to M$ para cada $\mathcal{L}$-fórmula $\varphi(x_1, \dots, x_n, y)$. Defina recursivamente $A_{k+1} = A_k \cup \{h_\varphi(\bar{a}) : \varphi \in \mathrm{Form}(\mathcal{L}),\ \bar{a} \in A_k^{<\omega}\}$ e ponha $A = \bigcup_{k < \omega} A_k$. Como $|\mathrm{Form}(\mathcal{L})| = |\mathcal{L}| + \aleph_0 \le \kappa$ e $|A_k^{<\omega}| = \kappa$ pela aritmética de cardinais infinitos, a indução dá $|A_k| = \kappa$ para todo $k < \omega$, logo $|A| = \aleph_0 \cdot \kappa = \kappa$. O fechamento sob constantes e símbolos de função vale porque $\exists y\,(y = c)$ e $\exists y\,(y = f(\bar{x}))$ têm testemunhas de Skolem em $A$. Para qualquer fórmula $\varphi(\bar{x}, y)$ e $\bar{a} \in A^n$, existe $k$ com $\bar{a} \in A_k^n$; se $\mathcal{M} \models \exists y\,\varphi(\bar{a}, y)$, então $h_\varphi(\bar{a}) \in A_{k+1} \subseteq A$ testemunha $\varphi(\bar{a}, y)$ em $\mathcal{M}$. Pelo teste de Tarski-Vaught (indução estrutural sobre $\varphi$), $\mathcal{A} \preceq \mathcal{M}$. A parte (2) segue por compacidade sobre $\mathrm{ElDiag}(\mathcal{M}) \cup \{c_\alpha \neq c_\beta : \alpha < \beta < \kappa\}$ seguida de (1) sobre o conjunto semente $\{c_\alpha^{\mathcal{N}} : \alpha < \kappa\}$.

## Exemplo resolvido

Modele uma etapa finita de fechamento de Skolem para ver como o fechamento de testemunhas cresce antes de estabilizar. Suponha que um conjunto semente finito tenha $|X_0| = 3$ elementos e apliquemos $r = 2$ funções de Skolem unárias $h_1, h_2$ com saídas novas disjuntas a cada passo, por $k = 3$ etapas. Na etapa 0 há 3 elementos; a etapa 1 acrescenta no máximo $2 \cdot 3 = 6$ (total $3 \cdot 3 = 9$); a etapa 2 multiplica por $(1 + r) = 3$ até 27; a etapa 3 chega a $3 \cdot (1 + 2)^3 = 81$ elementos. No fecho algébrico de $\mathbb{Q}$ dentro de $\mathbb{R}$, partindo de $X = \emptyset$ na assinatura enumerável $\{0, 1, +, \cdot, <\}$ produz-se o corpo algébrico real enumerável $\mathbb{R}_{\mathrm{alg}} \preceq (\mathbb{R}, +, \cdot, <)$, que é enumerável mas satisfaz toda sentença de primeira ordem verdadeira em $\mathbb{R}$.

## Contraexemplo

A hipótese de infinitude sobre $\mathcal{M}$ é essencial para o Löwenheim-Skolem ascendente. Se $\mathcal{M}$ é uma estrutura finita de tamanho $n$ (digamos $M = \{0, 1, 2\}$), então $\mathcal{M}$ satisfaz a sentença de primeira ordem $\exists x_1\,\exists x_2\,\exists x_3\,\forall y\,(y = x_1 \lor y = x_2 \lor y = x_3)$, que força toda estrutura elementarmente equivalente — e toda extensão elementar — a ter cardinalidade no máximo 3. Logo, nenhuma estrutura finita tem extensão elementar infinita.

### Erro comum

Um equívoco difundido é que o paradoxo de Skolem prova que ZFC é inconsistente porque um modelo enumerável satisfaz "$\mathbb{R}$ é não enumerável". A não enumerabilidade não é absoluta entre modelos transitivos ou não transitivos: uma bijeção $f \colon \mathbb{N} \to \mathbb{R}^M$ existe no universo externo $V$, mas $f$ simplesmente não é um elemento de $M$.

## Conceitos relacionados

Esta aula se apoia em Satisfação e verdade de Tarski, Conjuntos enumeráveis e Prova por casos.

# Satisfação e verdade de Tarski

A sintaxe especifica quais cadeias de caracteres são fórmulas bem formadas e as estruturas interpretam os símbolos não lógicos, mas ainda precisamos de uma definição rigorosa de quando uma fórmula é verdadeira em uma estrutura. Alfred Tarski resolveu esse problema definindo a relação de satisfação $\mathcal{M} \models \varphi[s]$ por recursão estrutural sobre $\varphi$, reduzindo afirmações quantificadas complexas a verificações atômicas e atualizações de atribuições de variáveis. Uma vez definida a satisfação, a verdade de uma sentença torna-se independente da atribuição, abrindo caminho para a consequência semântica, a teoria dos modelos e a definibilidade.

## Cláusulas recursivas de Tarski para fórmulas atômicas e booleanas

Dada uma $\mathcal{L}$-estrutura $\mathcal{M}$ e uma atribuição $s \colon \mathrm{Var} \to M$, a satisfação de fórmulas atômicas fundamenta-se diretamente na denotação de termos: $\mathcal{M} \models (t_1 = t_2)[s]$ se, e somente se, $\bar{s}(t_1) = \bar{s}(t_2)$, e $\mathcal{M} \models R(t_1, \dots, t_n)[s]$ se, e somente se, $(\bar{s}(t_1), \dots, \bar{s}(t_n)) \in R^{\mathcal{M}}$. Os conectivos booleanos seguem as tabelas-verdade clássicas: $\mathcal{M} \models (\neg\varphi)[s]$ se, e somente se, $\mathcal{M} \not\models \varphi[s]$, $\mathcal{M} \models (\varphi \land \psi)[s]$ se, e somente se, ambas valem, e $\mathcal{M} \models (\varphi \to \psi)[s]$ se, e somente se, $\mathcal{M} \not\models \varphi[s]$ ou $\mathcal{M} \models \psi[s]$.

## Cláusulas dos quantificadores e verdade de sentenças

Os quantificadores percorrem todo o domínio $M$ por meio de atualizações de atribuição em uma única variável:
$$\mathcal{M} \models (\forall x\,\varphi)[s] \iff \text{para todo } a \in M,\ \mathcal{M} \models \varphi[s[x \mapsto a]],$$
$$\mathcal{M} \models (\exists x\,\varphi)[s] \iff \text{existe } a \in M \text{ tal que } \mathcal{M} \models \varphi[s[x \mapsto a]].$$
Pelo Teorema da Coincidência, se $s$ e $s'$ coincidem em $\mathrm{FV}(\varphi)$, então $\mathcal{M} \models \varphi[s] \iff \mathcal{M} \models \varphi[s']$. Em particular, para qualquer **sentença** ($\mathrm{FV}(\sigma) = \emptyset$), a satisfação é independente de $s$: ou toda atribuição satisfaz $\sigma$ ($\mathcal{M} \models \sigma$, verdadeira em $\mathcal{M}$) ou nenhuma satisfaz ($\mathcal{M} \models \neg\sigma$).

## Conjuntos de satisfação e alternância de quantificadores em modelos finitos

Para uma fórmula $\varphi(x_1, \dots, x_k)$, seu **conjunto de satisfação** em $\mathcal{M}$ é $\varphi^{\mathcal{M}} = \{\bar{a} \in M^k : \mathcal{M} \models \varphi[\bar{a}]\}$. Em um modelo finito, $\forall x$ atua como uma interseção finita sobre $M$ e $\exists x$ atua como uma projeção finita sobre as coordenadas restantes. Inverter a ordem dos quantificadores $\forall x\,\exists y$ versus $\exists y\,\forall x$ altera se a testemunha $y$ pode depender de $x$, produzindo contagens de satisfação nitidamente diferentes.

## Definição

Seja $\mathcal{M}$ uma $\mathcal{L}$-estrutura com domínio $M$. A **relação de satisfação de Tarski** $\mathcal{M} \models \varphi[s]$ é a única relação sobre $\mathrm{Form}(\sigma) \times M^{\mathrm{Var}}$ definida por recursão sobre $\varphi$ (válida pela leitura única):
1. $\mathcal{M} \models (t_1 = t_2)[s] \iff \bar{s}(t_1) = \bar{s}(t_2)$;
2. $\mathcal{M} \models R(t_1, \dots, t_n)[s] \iff (\bar{s}(t_1), \dots, \bar{s}(t_n)) \in R^{\mathcal{M}}$;
3. $\mathcal{M} \models (\neg\varphi)[s] \iff \mathcal{M} \not\models \varphi[s]$, e $\mathcal{M} \models (\varphi \land \psi)[s] \iff \mathcal{M} \models \varphi[s]$ e $\mathcal{M} \models \psi[s]$;
4. $\mathcal{M} \models (\exists x\,\varphi)[s] \iff \exists a \in M\ (\mathcal{M} \models \varphi[s[x \mapsto a]])$, com $\forall x\,\varphi \equiv \neg\exists x\,\neg\varphi$.

## Teorema

**Teorema da Coincidência e Substituição de Fórmulas.** Seja $\mathcal{M}$ uma $\mathcal{L}$-estrutura e $\varphi \in \mathrm{Form}(\sigma)$.
1. Se $s, s' \colon \mathrm{Var} \to M$ coincidem em $\mathrm{FV}(\varphi)$, então $\mathcal{M} \models \varphi[s] \iff \mathcal{M} \models \varphi[s']$.
2. Se um termo $u$ é livre para $x$ em $\varphi$, então $\mathcal{M} \models \varphi[u/x][s] \iff \mathcal{M} \models \varphi[s[x \mapsto \bar{s}(u)]]$.

## Demonstração

Prove (1) por indução estrutural sobre $\varphi$. Para fórmulas atômicas, (1) decorre da coincidência de termos. Os conectivos booleanos preservam a equivalência imediatamente, pois $\mathrm{FV}(\neg\psi) = \mathrm{FV}(\psi)$ e $\mathrm{FV}(\psi_1 \land \psi_2) = \mathrm{FV}(\psi_1) \cup \mathrm{FV}(\psi_2)$. Para $\varphi = \exists x\,\psi$, suponha que $s$ e $s'$ coincidem em $\mathrm{FV}(\exists x\,\psi) = \mathrm{FV}(\psi) \setminus \{x\}$. Então, para todo $a \in M$, as aplicações atualizadas $s[x \mapsto a]$ e $s'[x \mapsto a]$ coincidem em todo o $\mathrm{FV}(\psi)$. Pela hipótese de indução sobre $\psi$, $\mathcal{M} \models \psi[s[x \mapsto a]] \iff \mathcal{M} \models \psi[s'[x \mapsto a]]$ para todo $a \in M$, de modo que quantificar existencialmente sobre $a \in M$ fornece $\mathcal{M} \models (\exists x\,\psi)[s] \iff \mathcal{M} \models (\exists x\,\psi)[s']$. A parte (2) segue pela mesma indução, usando a hipótese de livre para no passo do quantificador $\exists y\,\psi$ (com $y \neq x$) para garantir que $y \notin \mathrm{Var}(u)$, de modo que $\overline{s[y \mapsto b]}(u) = \bar{s}(u)$ e as duas atualizações comutam.

## Exemplo resolvido

Considere o grafo direcionado $\mathcal{M} = (\{0, 1, 2, 3, 4\}, E)$ em que $(a, b) \in E$ se, e somente se, $a < b$. Conte quantos pares $(a, b) \in M^2$ satisfazem $\varphi(x, y) \equiv E(x, y) \land \exists z\,(E(x, z) \land E(z, y))$. Um par $(a, b)$ satisfaz $\varphi$ se, e somente se, existe um inteiro $z \in M$ estritamente entre $a$ e $b$, o que ocorre se, e somente se, $b - a \ge 2$. Os pares válidos $(a, b)$ são $(0, 2), (0, 3), (0, 4), (1, 3), (1, 4), (2, 4)$, logo $|\varphi^{\mathcal{M}}| = \binom{4}{2} = 6$. Em contraste, a sentença $\forall x\,\exists y\,E(x, y)$ é falsa em $\mathcal{M}$ porque $x = 4$ não tem aresta de saída, enquanto $\exists x\,\forall y\,\neg E(x, y)$ é verdadeira com testemunha $x = 4$.

## Contraexemplo

Para uma fórmula aberta, a verdade não é uma dicotomia em $\mathcal{M}$: é possível que nem $\varphi$ nem $\neg\varphi$ valham para todas as atribuições. Em $(\mathbb{Z}, <)$, a fórmula aberta $x > 0$ não satisfaz nem $\forall s\,(\mathcal{M} \models (x > 0)[s])$ nem $\forall s\,(\mathcal{M} \models \neg(x > 0)[s])$, porque $s(x) = 1$ satisfaz $x > 0$ enquanto $s'(x) = -1$ satisfaz $\neg(x > 0)$. Somente sentenças satisfazem a lei semântica do terceiro excluído $\mathcal{M} \models \sigma$ ou $\mathcal{M} \models \neg\sigma$.

### Erro comum

Os estudantes frequentemente tratam $\mathcal{M} \not\models \varphi$ para uma fórmula aberta como equivalente a $\mathcal{M} \models \neg\varphi$. Se a validade universal em $\mathcal{M}$ for escrita como $\mathcal{M} \models \varphi$ (significando verdadeira sob toda atribuição), então $\mathcal{M} \not\models \varphi$ significa apenas que *alguma* atribuição falsifica $\varphi$, e não que *toda* atribuição o faça.

## Conceitos relacionados

Esta aula baseia-se em Atribuições de variáveis e Quantificadores: universal e existencial. Ela fornece a base para Validade e consequência semântica, Teorema de Löwenheim-Skolem, Conjuntos definíveis e Equivalência elementar.

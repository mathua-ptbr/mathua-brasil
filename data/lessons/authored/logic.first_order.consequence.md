# Validade e consequência semântica

A matemática não pergunta apenas se um enunciado vale em uma estrutura escolhida, como os inteiros, mas se ele decorre inevitavelmente de uma lista de axiomas em *toda* estrutura que satisfaça esses axiomas. A consequência semântica ($\Gamma \models \varphi$) formaliza essa implicação modelo-teórica em todas as $\mathcal{L}$-estruturas e atribuições, enquanto a validade ($\models \varphi$) isola leis puramente lógicas que valem independentemente de como os símbolos não lógicos são interpretados. Juntas, elas fornecem o alvo semântico que os sistemas formais de prova buscam capturar.

## Validade lógica, satisfatibilidade e contramodelos

Uma fórmula $\varphi$ é **válida** ($\models \varphi$) se $\mathcal{M} \models \varphi[s]$ vale para toda $\mathcal{L}$-estrutura $\mathcal{M}$ e toda atribuição $s \colon \mathrm{Var} \to M$. Um conjunto de fórmulas $\Gamma$ é **satisfatível** se existem $\mathcal{M}$ e $s$ tais que $\mathcal{M} \models \gamma[s]$ para todo $\gamma \in \Gamma$. Consequentemente, $\varphi$ é válida se e somente se $\{\neg\varphi\}$ é insatisfatível, e um único **contramodelo** $(\mathcal{M}, s)$ com $\mathcal{M} \models \neg\varphi[s]$ refuta a validade.

## Consequência semântica e o teorema da dedução semântica

Uma fórmula $\varphi$ é **consequência semântica** de um conjunto de premissas $\Gamma$, escrito $\Gamma \models \varphi$, se para toda estrutura $\mathcal{M}$ e atribuição $s$, sempre que $\mathcal{M} \models \gamma[s]$ para todo $\gamma \in \Gamma$, também temos $\mathcal{M} \models \varphi[s]$. A consequência semântica é reflexiva ($\Gamma \cup \{\varphi\} \models \varphi$), monótona ($\Gamma \subseteq \Delta$ e $\Gamma \models \varphi \implies \Delta \models \varphi$) e transitiva (corte). Além disso, $\Gamma \cup \{\psi\} \models \varphi$ vale se e somente se $\Gamma \models (\psi \to \varphi)$, que é o Teorema da Dedução Semântica.

## Espectro de domínio finito e contagem de contramodelos

Sobre um universo finito fixo $M$ de tamanho $d$, podemos contar quantas interpretações de uma assinatura tornam todas as premissas em $\Gamma$ verdadeiras enquanto falsificam $\varphi$. Cada uma dessas interpretações é um contramodelo finito que demonstra $\Gamma \not\models \varphi$. Reciprocamente, a equivalência semântica $\varphi \equiv \psi$ ($\varphi \models \psi$ e $\psi \models \varphi$) garante conjuntos de satisfação idênticos em toda estrutura, incluindo todos os domínios finitos.

## Definição

Sejam $\Gamma \subseteq \mathrm{Form}(\sigma)$ e $\varphi \in \mathrm{Form}(\sigma)$.
1. $\Gamma$ **implica semanticamente** $\varphi$ ($\Gamma \models \varphi$) se, e somente se, para toda $\mathcal{L}(\sigma)$-estrutura $\mathcal{M}$ e toda atribuição $s \colon \mathrm{Var} \to M$, se $\mathcal{M} \models \gamma[s]$ para todo $\gamma \in \Gamma$, então $\mathcal{M} \models \varphi[s]$.
2. $\varphi$ é **logicamente válida** ($\models \varphi$) se, e somente se, $\emptyset \models \varphi$.
3. $\varphi$ e $\psi$ são **logicamente equivalentes** ($\varphi \equiv \psi$) se, e somente se, $\models (\varphi \leftrightarrow \psi)$.

## Teorema

**Equivalência entre Dedução Semântica e Refutação.** Para qualquer conjunto de fórmulas $\Gamma$ e fórmulas $\varphi, \psi \in \mathrm{Form}(\sigma)$:
1. $\Gamma \cup \{\psi\} \models \varphi$ se e somente se $\Gamma \models (\psi \to \varphi)$.
2. $\Gamma \models \varphi$ se e somente se $\Gamma \cup \{\neg\varphi\}$ é insatisfatível.

## Demonstração

Para (1), suponha $\Gamma \cup \{\psi\} \models \varphi$ e seja $(\mathcal{M}, s)$ satisfazendo toda fórmula em $\Gamma$. Ou $\mathcal{M} \not\models \psi[s]$, caso em que $\mathcal{M} \models (\psi \to \varphi)[s]$ pela cláusula da implicação de Tarski, ou $\mathcal{M} \models \psi[s]$, caso em que $(\mathcal{M}, s)$ satisfaz $\Gamma \cup \{\psi\}$ e, portanto, $\mathcal{M} \models \varphi[s]$, dando novamente $\mathcal{M} \models (\psi \to \varphi)[s]$. Reciprocamente, suponha $\Gamma \models (\psi \to \varphi)$ e seja $(\mathcal{M}, s)$ satisfazendo $\Gamma \cup \{\psi\}$. Então $\mathcal{M} \models (\psi \to \varphi)[s]$ e $\mathcal{M} \models \psi[s]$, o que pela cláusula da implicação força $\mathcal{M} \models \varphi[s]$. Para (2), $\Gamma \not\models \varphi$ vale se, e somente se, existe $(\mathcal{M}, s)$ satisfazendo todo $\Gamma$ com $\mathcal{M} \not\models \varphi[s]$, o que pela cláusula da negação vale se, e somente se, $(\mathcal{M}, s)$ satisfaz $\Gamma \cup \{\neg\varphi\}$.

## Exemplo resolvido

Teste se $\exists x\,P(x) \land \exists x\,Q(x) \models \exists x\,(P(x) \land Q(x))$ em um domínio fixo $M$ de tamanho $d = 3$. Uma interpretação escolhe subconjuntos $P^{\mathcal{M}}, Q^{\mathcal{M}} \subseteq M$ ($2^3 = 8$ escolhas cada, 64 estruturas no total). Para satisfazer a premissa, tanto $P^{\mathcal{M}}$ quanto $Q^{\mathcal{M}}$ devem ser não vazios; para falsificar a conclusão, eles devem ser disjuntos ($P^{\mathcal{M}} \cap Q^{\mathcal{M}} = \emptyset$). Cada elemento $a \in M$ pode ser colocado apenas em $P$, apenas em $Q$ ou em nenhum ($3^d = 27$ pares disjuntos), e subtraindo os pares em que $P = \emptyset$ ($2^d$), $Q = \emptyset$ ($2^d$) e somando de volta $P = Q = \emptyset$ (1) obtemos $3^3 - 2 \cdot 2^3 + 1 = 27 - 16 + 1 = 12$ contramodelos em $M$. Como existe um contramodelo, a implicação falha.

## Contraexemplo

Uma fórmula pode ser válida em toda estrutura *finita* e ainda assim não ser logicamente válida. Seja $\sigma = \{<\}$ e seja $\theta$ a sentença que afirma que $<$ é uma ordem linear estrita sem elemento máximo:
$$\theta \equiv \forall x\,\neg(x < x) \land \forall x\,\forall y\,\forall z\,((x < y \land y < z) \to x < z) \land \forall x\,\forall y\,(x < y \lor x = y \lor y < x) \land \forall x\,\exists y\,(x < y).$$
Toda ordem linear finita não vazia tem um elemento máximo, então $\neg\theta$ é verdadeira em toda estrutura finita; no entanto, $(\mathbb{N}, <) \models \theta$, logo $\not\models \neg\theta$.

### Erro comum

Os estudantes frequentemente confundem $\varphi \models \forall x\,\varphi$ para uma fórmula aberta com a regra de fechamento universal no nível de sentenças. Sob a definição de $\Gamma \models \varphi$ que preserva atribuições, $P(x) \not\models \forall x\,P(x)$, pois uma estrutura com $M = \{0, 1\}$, $P^{\mathcal{M}} = \{0\}$ e $s(x) = 0$ satisfaz $P(x)[s]$ enquanto falsifica $\forall x\,P(x)[s]$.

## Conceitos relacionados

Esta aula se baseia em Satisfação e verdade de Tarski e em Tautologias, contradições e contingências. Ela fornece a base para Correção de sistemas de prova, Equivalência elementar e Eliminação de quantificadores.

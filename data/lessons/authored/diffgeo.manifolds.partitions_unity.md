# Partições da unidade suaves

As partições da unidade suaves convertem construções locais em construções globais. Elas existem em variedades diferenciáveis e são funções de suporte compacto (bump functions) normalizadas que somam um.

## Definição

Seja $\{U_\alpha\}$ uma cobertura aberta de uma variedade diferenciável $M$. Uma partição da unidade suave subordinada à cobertura é uma família de funções suaves $\rho_i:M\to[0,1]$ tal que os suportes $\operatorname{supp}\rho_i=\{x:\rho_i(x)\ne0\}$ formam uma família localmente finita, cada suporte está contido em algum $U_\alpha$, e $\sum_i\rho_i(x)=1$ para todo $x\in M$. Em uma variedade compacta ou em um subconjunto compacto, a soma pode ser tomada finita. As funções de suporte compacto suaves no espaço euclidiano se anulam fora de uma bola compacta e valem 1 em uma bola menor.

## Teorema e demonstração

**Teorema.** Toda cobertura aberta de uma variedade diferenciável admite uma partição da unidade suave subordinada. Se tensores $(0,2)$ semidefinidos positivos $g_\alpha$ definidos localmente são dados sobre a cobertura, então
$$g=\sum_i\rho_i\,g_{\alpha(i)}$$
define um tensor global suave semidefinido positivo, e é definido positivo se ao menos uma parcela for definida positiva em cada ponto. As somas locais são finitas por causa da finitude local.

**Esboço da demonstração.** Tome um refinamento localmente finito por bolas coordenadas cujos fechos estão contidos nos abertos originais. Coloque uma função de suporte compacto suave em torno de cada bola que seja positiva em uma bola menor que ainda cobre $M$. A soma global $S=\sum_i\psi_i$ é localmente finita, suave e estritamente positiva. Defina $\rho_i=\psi_i/S$; a suavidade de $S>0$ preserva a suavidade de cada $\rho_i$, e os pesos somam um. A finitude local faz com que cada ponto veja apenas um número finito de termos não nulos.

## Exemplo resolvido

Cubra $S^1$ com dois arcos sobrepostos $U_1$ e $U_2$. Escolha funções de suporte compacto suaves $\psi_1$ com suporte em $U_1$ e $\psi_2$ com suporte em $U_2$ tais que $\psi_1+\psi_2>0$ em todos os pontos. Em um ponto onde $\psi_1=2/3$ e $\psi_2=1/3$, defina
$$\rho_1=\frac{2/3}{2/3+1/3}=\frac23,\qquad \rho_2=\frac{1/3}{2/3+1/3}=\frac13.$$
Então $\rho_1+\rho_2=1$. Ao longo de um vetor tangente, $\rho_1'+\rho_2'=0$, de modo que, em uma partição com três funções, a derivada da terceira é a soma negativa das derivadas das outras duas.

## Contraexemplo

Em $\mathbb R$, defina $\rho(x)=0$ para $x\le0$ e $\rho(x)=1$ para $x>0$. Esta função não é contínua em 0, portanto não pode fazer parte de uma partição suave. Uma família infinita que não é localmente finita também pode falhar, pois infinitas funções de suporte compacto não nulas próximas de um ponto tornam a soma indefinida.

## Erros comuns

Uma partição da unidade em uma variedade não compacta é localmente finita, mas não necessariamente finita. Além disso, as funções de suporte compacto devem ser normalizadas pela sua soma positiva; funções de suporte compacto não normalizadas não somam um.

## Conceitos relacionados

Baseia-se em atlas suaves, vizinhanças tubulares e compacidade. É usada para construir métricas riemannianas, conexões e medidas de Haar em grupos de Lie.

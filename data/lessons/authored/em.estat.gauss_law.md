# Lei de Gauss para o fluxo elétrico

O fluxo elétrico mede com que intensidade um campo elétrico atravessa uma dada superfície, ponderando a componente do campo normal à superfície pela sua área. A lei de Gauss revela uma profunda propriedade global de conservação dos campos com dependência do inverso do quadrado: o fluxo elétrico total para fora através de qualquer superfície fechada depende exclusivamente da carga elétrica líquida encerrada em seu interior, independentemente da forma da superfície ou de onde estejam as cargas externas. Embora a lei de Gauss valha para todo campo eletrostático ou eletrodinâmico sem exceção, ela se torna uma ferramenta algébrica direta para calcular $\mathbf{E}$ sempre que a simetria esférica, cilíndrica ou planar torna o campo normal uniforme sobre uma superfície gaussiana escolhida.

## Fluxo de campo uniforme através de uma superfície inclinada

Para uma superfície plana de área $A$ com vetor unitário normal $\hat{\mathbf{n}}$ colocada em um campo elétrico uniforme $\mathbf{E}$, o fluxo elétrico é o produto escalar
$$\Phi_E = \mathbf{E} \cdot (A\hat{\mathbf{n}}) = E A \cos\theta,$$
em que $\theta$ é o ângulo entre $\mathbf{E}$ e a normal à superfície $\hat{\mathbf{n}}$. O fluxo é máximo quando o campo é perpendicular ao plano ($\theta = 0^\circ$) e se anula quando o campo tangencia a superfície paralelamente a ela ($\theta = 90^\circ$).

## Carga encerrada e fluxo gaussiano total

Para qualquer superfície fechada orientável $S$ que encerra carga líquida $Q_{\text{enc}}$, a lei de Gauss afirma que
$$\Phi_E = \oint_S \mathbf{E} \cdot d\mathbf{A} = \frac{Q_{\text{enc}}}{\varepsilon_0}.$$
Por convenção padrão, $d\mathbf{A} = \hat{\mathbf{n}}\,dA$ aponta para fora do volume encerrado. Carga encerrada positiva produz fluxo líquido para fora, carga encerrada negativa produz fluxo líquido para dentro e cargas externas contribuem com fluxo líquido nulo, pois toda linha de campo que entra na superfície fechada também sai dela.

## Campos simétricos de cascas esféricas e planares

Quando a simetria força $\mathbf{E}$ a ter módulo constante e ser paralelo a $\hat{\mathbf{n}}$ sobre uma superfície gaussiana, a integral do fluxo se fatora como $E A_{\text{ef}} = Q_{\text{enc}}/\varepsilon_0$. Três resultados canônicos decorrem imediatamente:
- **Placa uniforme infinita** com densidade superficial $\sigma$: $E = |\sigma|/(2\varepsilon_0)$ em cada lado.
- **Esfera uniformemente carregada** de raio $R$ e densidade volumétrica $\rho$: no interior ($r < R$), $E(r) = \rho r / (3\varepsilon_0)$; no exterior ($r \ge R$), $E(r) = Q/(4\pi\varepsilon_0 r^2)$.
- **Linha uniforme infinita** com densidade linear $\lambda$: $E(s) = |\lambda|/(2\pi\varepsilon_0 s)$.

## Definição

O fluxo elétrico através de uma superfície orientada $S$ é $\Phi_E = \int_S \mathbf{E}\cdot d\mathbf{A}$, com unidade no SI $\text{N}\cdot\text{m}^2/\text{C} = \text{V}\cdot\text{m}$ e dimensões $\text{M}\cdot\text{L}^3\cdot\text{T}^{-3}\cdot\text{I}^{-1}$. A permissividade do vácuo $\varepsilon_0 \approx 8,854 \times 10^{-12}\text{ C}^2/(\text{N}\cdot\text{m}^2)$ tem dimensões $\text{M}^{-1}\cdot\text{L}^{-3}\cdot\text{T}^4\cdot\text{I}^2$. Para superfícies fechadas, $d\mathbf{A}$ sempre assume a orientação da normal para fora. Na forma diferencial, a lei de Gauss é $\nabla \cdot \mathbf{E} = \rho / \varepsilon_0$.

## Dedução

Coloque uma carga puntiforme $q$ no interior de uma superfície fechada $S$. Cada elemento de superfície $d\mathbf{A}$ no deslocamento $\mathbf{r}$ a partir de $q$ subtende um ângulo sólido com sinal $d\Omega = (\hat{\mathbf{r}} \cdot d\mathbf{A})/r^2$. Substituindo o campo de Coulomb $\mathbf{E} = q\hat{\mathbf{r}}/(4\pi\varepsilon_0 r^2)$ na integral de superfície, obtém-se
$$\oint_S \mathbf{E} \cdot d\mathbf{A} = \frac{q}{4\pi\varepsilon_0} \oint_S \frac{\hat{\mathbf{r}} \cdot d\mathbf{A}}{r^2} = \frac{q}{4\pi\varepsilon_0} \oint_S d\Omega.$$
Como $q$ está estritamente no interior de $S$, a superfície fechada subtende o ângulo sólido total $4\pi\text{ sr}$, resultando em $\Phi_E = q/\varepsilon_0$. Se $q$ está fora de $S$, todo raio partindo de $q$ entra e sai de $S$ um número igual de vezes com sinais opostos de $\hat{\mathbf{r}} \cdot d\mathbf{A}$, de modo que $\oint_S d\Omega = 0$. Somando sobre todas as cargas puntiformes por superposição, obtém-se $\oint_S \mathbf{E} \cdot d\mathbf{A} = Q_{\text{enc}}/\varepsilon_0$. Aplicando o teorema da divergência, recupera-se imediatamente $\nabla \cdot \mathbf{E} = \rho/\varepsilon_0$.

## Exemplo resolvido

Uma esfera sólida isolante de raio $R = 0,20\text{ m}$ possui densidade volumétrica de carga uniforme $\rho = 17,708\,\mu\text{C/m}^3$ (equivalentemente $\rho/\varepsilon_0 = 2,00 \times 10^6\text{ V/m}^2$). Determine o módulo do campo elétrico em $r = 0,12\text{ m}$ no interior da esfera.

1. Escolha uma superfície gaussiana esférica concêntrica de raio $r = 0,12\text{ m} < R$.
2. A carga encerrada é $Q_{\text{enc}} = \rho \cdot \frac{4}{3}\pi r^3$, enquanto a área da superfície gaussiana é $4\pi r^2$.
3. A lei de Gauss fornece $E(4\pi r^2) = \frac{4\pi \rho r^3}{3\varepsilon_0}$, logo
$$E(r) = \frac{\rho r}{3\varepsilon_0} = \frac{(2,00 \times 10^6\text{ V/m}^2)(0,12\text{ m})}{3} = 8,0 \times 10^4\text{ V/m} = 80\text{ kV/m}.$$
Verificação de unidades: $(\text{C/m}^3)\cdot\text{m} / (\text{C}^2/(\text{N}\cdot\text{m}^2)) = \text{N/C} = \text{V/m}$.

## Casos limites e validade

- **Universalidade exata:** $\oint_S \mathbf{E}\cdot d\mathbf{A} = Q_{\text{enc}}/\varepsilon_0$ permanece exata mesmo para cargas em movimento e ondas eletromagnéticas, pois $\nabla \cdot \mathbf{E} = \rho/\varepsilon_0$ é uma das equações completas de Maxwell.
- **Limite de simetria para resolver $\mathbf{E}$:** Uma placa quadrada finita não possui simetria planar infinita, então $E$ varia ao longo de uma caixa gaussiana e não pode ser retirado da integral; a aproximação da caixa gaussiana só se torna válida a distâncias $z$ muito menores que a largura da placa.
- **Continuidade em $r = R$:** Substituindo $r = R$ na fórmula do interior, obtém-se $\rho R/(3\varepsilon_0) = Q/(4\pi\varepsilon_0 R^2)$, coincidindo continuamente com o campo de carga puntiforme do exterior.

### Erro comum

Usar o ângulo entre $\mathbf{E}$ e o plano da superfície em vez do ângulo entre $\mathbf{E}$ e a normal à superfície $\hat{\mathbf{n}}$ em $\Phi_E = E A \cos\theta$, ou concluir que $\Phi_E = 0$ implica $\mathbf{E} = \mathbf{0}$ em toda a superfície gaussiana, em vez de apenas carga líquida encerrada nula.

## Conceitos relacionados

Esta aula se baseia em Campo elétrico e linhas de campo e no Teorema da divergência. Ela fornece a base para as equações de Poisson e Laplace na eletrostática, Equilíbrio eletrostático em condutores e blindagem, Deslocamento elétrico D e dielétricos lineares, Densidade de corrente elétrica e continuidade de carga e Equações de Maxwell na forma diferencial.

# Paramagnetismo, diamagnetismo e ferromagnetismo

A matéria exibe três respostas magnéticas fundamentalmente diferentes, dependendo da estrutura eletrônica atômica e das interações coletivas de spin. Os **diamagnetos** (como bismuto, cobre e água) não possuem dipolos atômicos permanentes; um campo aplicado induz minúsculas correntes orbitais opostas ($\chi_m < 0$, $|\chi_m| \sim 10^{-5}$), repelindo fracamente o campo. Os **paramagnetos** (como alumínio e oxigênio) contêm spins eletrônicos desemparelhados cujos dipolos permanentes se alinham fracamente com o campo, contra a agitação térmica ($\chi_m > 0$, $\chi_m \propto 1/T$). Os **ferromagnetos** (ferro, cobalto, níquel) travam spins vizinhos paralelamente por meio do acoplamento de troca quântico, formando domínios magnéticos macroscópicos e alcançando permeabilidade enorme ($\mu_r \sim 10^2\text{–}10^5$), saturação e histerese abaixo da temperatura de Curie $T_C$.

## Lei de Curie para a suscetibilidade e magnetização paramagnéticas

Em um paramagneto diluído ideal à temperatura absoluta $T$ sob campo aplicado fraco ($m B \ll k_B T$), a aleatorização térmica compete com o alinhamento magnético para produzir a lei de Curie:
$$\chi_m(T) = \frac{C_C}{T}, \qquad M = \chi_m H = \frac{C_C}{T} H,$$
onde $C_C$ é a constante de Curie do material (unidade SI $\text{K}$). Resfriar um paramagneto reduz a agitação térmica e aumenta a suscetibilidade inversamente com a temperatura.

## Aumento do fluxo magnético em um núcleo ferromagnético de alta permeabilidade

Inserir um núcleo ferromagnético macio de permeabilidade relativa efetiva $\mu_r \gg 1$ em uma bobina toroidal fechada de $N$ espiras, circunferência média $\ell = 2\pi r$ e área de seção transversal $A$ amplifica o campo magnético e o fluxo por um fator $\mu_r$:
$$H = \frac{N I}{\ell}, \qquad B = \mu_0 \mu_r H, \qquad \Phi_B = B A = \frac{\mu_0 \mu_r N I A}{\ell}.$$
No aço para transformadores, o alto $\mu_r$ confina praticamente todo o fluxo magnético dentro do núcleo, mantendo pequena a corrente de magnetização $I$.

## Relutância do circuito magnético e fluxo no entreferro

Um núcleo ferromagnético fechado interrompido por um entreferro estreito de comprimento $g$ comporta-se como um circuito CC em série acionado pela **força magnetomotriz** $\mathcal{F} = N I$:
$$\Phi_B = \frac{N I}{\mathcal{R}_{\text{core}} + \mathcal{R}_{\text{gap}}}, \qquad \mathcal{R}_{\text{core}} = \frac{\ell_{\text{core}}}{\mu_0 \mu_r A}, \qquad \mathcal{R}_{\text{gap}} = \frac{g}{\mu_0 A}.$$
Mesmo um entreferro minúsculo ($g \ll \ell_{\text{core}}$) frequentemente domina a relutância total sempre que $g > \ell_{\text{core}}/\mu_r$, estabilizando a linearidade do indutor e armazenando a maior parte da energia magnética no entreferro.

## Definição

A suscetibilidade magnética $\chi_m = M/H$ é adimensional, a constante de Curie $C_C = \chi_m T$ tem unidade SI kelvin ($\text{K}$), a força magnetomotriz $\mathcal{F} = N I$ tem unidade ampère-espira ($\text{A}$, dimensão $\text{I}$) e a relutância magnética $\mathcal{R} = \mathcal{F}/\Phi_B = \ell/(\mu A)$ tem unidade SI henry inverso ($\text{A/Wb} = \text{H}^{-1}$, dimensão $\text{M}^{-1}\cdot\text{L}^{-2}\cdot\text{T}^2\cdot\text{I}^2$). Acima da temperatura de Curie $T_C$, a ordem de troca ferromagnética se desfaz em paramagnetismo, seguindo a lei de Curie-Weiss $\chi_m = C_C / (T - T_C)$.

## Dedução

Aplique a lei de Ampère para $\mathbf{H}$ ao longo da linha central de um núcleo ferromagnético com entreferro, de comprimento do caminho no núcleo $\ell_c$, comprimento do entreferro $g$ e área de seção transversal uniforme $A$ (desprezando o espraiamento quando $g \ll \sqrt{A}$):
$$\oint \mathbf{H}\cdot d\mathbf{l} = H_c \ell_c + H_g g = N I.$$
Pela continuidade do fluxo normal na interface núcleo-ar ($B_{2\perp} = B_{1\perp}$), ambas as seções carregam o mesmo fluxo magnético $\Phi_B = B A$, de modo que $H_c = \Phi_B/(\mu_0 \mu_r A)$ e $H_g = \Phi_B/(\mu_0 A)$. Substituindo na lei de Ampère, obtém-se
$$\Phi_B \left(\frac{\ell_c}{\mu_0 \mu_r A} + \frac{g}{\mu_0 A}\right) = N I \implies \Phi_B = \frac{N I}{\mathcal{R}_{\text{core}} + \mathcal{R}_{\text{gap}}}.$$
Observe a analogia algébrica exata com a lei de Ohm $I = \mathcal{E}/(R_1 + R_2)$: $\Phi_B \leftrightarrow I$, $N I \leftrightarrow \mathcal{E}$ e $\mathcal{R} \leftrightarrow R$.

## Exemplo resolvido

Um núcleo magnético de ferro ($\mu_r = 1000$, comprimento do núcleo $\ell_c = 0,40\text{ m}$, área de seção transversal $A = 5,0 \times 10^{-4}\text{ m}^2$) tem um entreferro estreito de largura $g = 1,6\text{ mm} = 1,6 \times 10^{-3}\text{ m}$ e é enrolado com $N = 200$ espiras percorridas por $I = 2,0\text{ A}$. Calcule o campo magnético efetivo $B$ no entreferro e o fluxo magnético $\Phi_B$.

1. Comprimento efetivo equivalente ao ar:
$$\ell_{\text{eff}} = \frac{\ell_c}{\mu_r} + g = \frac{0,40}{1000} + 0,0016 = 0,0004 + 0,0016 = 0,0020\text{ m}.$$
Observe que o entreferro de $1,6\text{ mm}$ responde por $80\%$ da relutância total!
2. Campo no entreferro $B = \Phi_B / A = \mu_0 N I / \ell_{\text{eff}}$:
$$B = \frac{(4\pi \times 10^{-7}\text{ T}\cdot\text{m/A})(200)(2,0\text{ A})}{0,0020\text{ m}} = 2,513 \times 10^{-1}\text{ T} \approx 0,251\text{ T}.$$
3. Fluxo magnético total: $\Phi_B = B A = (0,2513\text{ T})(5,0 \times 10^{-4}\text{ m}^2) = 1,257 \times 10^{-4}\text{ Wb} = 125,7\,\mu\text{Wb}$.
Verificação de unidades: $(\text{T}\cdot\text{m/A})\cdot\text{A}/\text{m} = \text{T}$, e $\text{T}\cdot\text{m}^2 = \text{Wb}$.

## Casos limites e validade

- **Saturação paramagnética em campo alto ($m B \gg k_B T$):** a lei de Curie $M = C_C H/T$ não pode crescer indefinidamente quando $T \to 0$; a magnetização satura suavemente em $M_{\text{sat}} = n_d m$ assim que todos os dipolos atômicos se alinham.
- **Histerese e perda no núcleo:** ferromagnetos reais percorrem um laço de histerese $B$-$H$ dependente do histórico; a área envolvida $\oint H\,dB$ é igual à energia dissipada como calor por unidade de volume por ciclo de magnetização CA, quebrando a unicidade de $\mu_r$.

### Erro comum

Desprezar um entreferro de milímetros em um núcleo ferromagnético porque $g \ll \ell_c$; dividir $\ell_c$ por $\mu_r \sim 10^3$ faz o pequeno entreferro carregar muito mais relutância do que todo o anel de ferro. Outra armadilha é usar a temperatura em Celsius em vez da temperatura absoluta em kelvin $T$ na lei de Curie $\chi_m = C_C/T$.

## Conceitos relacionados

Esta aula se apoia em Campo magnético auxiliar H e meios lineares. Ela fundamenta a engenharia de núcleos de transformadores, bobinas de alta indutância, ímãs permanentes e armazenamento magnético de dados.

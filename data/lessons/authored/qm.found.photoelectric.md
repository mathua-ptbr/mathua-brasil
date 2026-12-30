# Quanta de luz e o efeito fotoelétrico

Quando luz ultravioleta incide sobre uma superfície metálica limpa no vácuo, elétrons são ejetados instantaneamente mesmo com intensidade fraca, desde que a frequência óptica ultrapasse um limiar nítido $f_0$ que depende do metal. A eletrodinâmica clássica previa que qualquer frequência acabaria por ejetar elétrons após um atraso de acumulação e que luz mais intensa produziria elétrons mais rápidos. Em 1905, Einstein resolveu todas as anomalias propondo que a radiação eletromagnética entrega energia em quanta discretos (fótons) de energia $E = hf$, confirmado quantitativamente pelas medições de potencial de corte de Millikan em 1916.

## Energia do fóton e conversão frequência-comprimento de onda

Cada fóton de frequência $f$ e comprimento de onda no vácuo $\lambda = c/f$ carrega energia $E = hf = hc/\lambda$, onde $h = 6,626 \times 10^{-34}\,\mathrm{J\cdot s}$ e $hc \approx 1240\,\mathrm{eV\cdot nm}$. Aumentar a intensidade do feixe com $\lambda$ fixo multiplica o fluxo de fótons (fótons por segundo) sem alterar a energia de cada fóton individual.

## Função trabalho e frequência de corte

Os elétrons de condução no nível de Fermi situam-se abaixo do vácuo pela função trabalho $\phi$ ($2\text{--}5\,\mathrm{eV}$). A emissão por um único fóton ocorre se, e somente se, $hf \ge \phi$, definindo a frequência de corte $f_0 = \phi/h$ e o comprimento de onda de corte $\lambda_0 = hc/\phi$. Abaixo de $f_0$, nenhuma emissão por um único fóton ocorre, independentemente da intensidade.

## Potencial de corte e energia cinética máxima

Os elétrons de superfície que não sofrem colisões saem com energia cinética máxima $K_{\max} = hf - \phi$. A tensão de frenagem $V_0$ que detém os elétrons mais rápidos obedece a $e V_0 = K_{\max} = hf - \phi$, dando uma reta de coeficiente angular universal $h/e$ e intercepto $-\phi/e$.

## Definição

Com $h = 6,626 \times 10^{-34}\,\mathrm{J\cdot s}$ ($4,136 \times 10^{-15}\,\mathrm{eV\cdot s}$), $e = 1,602 \times 10^{-19}\,\mathrm{C}$ e $c = 3,00 \times 10^8\,\mathrm{m/s}$, um fóton de frequência $f$ ($\mathrm{Hz}$) e comprimento de onda $\lambda$ ($\mathrm{m}$) tem energia $E = hf = hc/\lambda$ ($\mathrm{J}$ ou $\mathrm{eV}$, dimensão $M L^2 T^{-2}$). Para a função trabalho $\phi > 0$ ($\mathrm{eV}$) e o potencial de corte $V_0 \ge 0$ ($\mathrm{V}$):
$$f_0 = \frac{\phi}{h}, \qquad \lambda_0 = \frac{hc}{\phi}, \qquad K_{\max} = e V_0 = hf - \phi \quad (hf \ge \phi).$$

## Dedução

Um elétron ligado no interior do metal por $W \ge \phi$ ($W = \phi$ no nível de Fermi) absorve um fóton de energia $hf$, saindo com $K = hf - W \le hf - \phi = K_{\max}$. Deter o elétron mais rápido com a tensão de frenagem $-V_0$ impõe $K_{\max} - eV_0 = 0$, resultando em $V_0(f) = (h/e)f - \phi/e$ com coeficiente angular universal $h/e$ independente da intensidade.

## Exemplo resolvido

Luz de comprimento de onda $\lambda = 310\,\mathrm{nm}$ ilumina sódio ($\phi = 2,28\,\mathrm{eV}$). Usando $hc = 1240\,\mathrm{eV\cdot nm}$, determine $E$, $K_{\max}$ e $V_0$.

1. Energia do fóton: $E = 1240/310 = 4,00\,\mathrm{eV}$. Verificação de unidades: $(\mathrm{eV\cdot nm})/\mathrm{nm} = \mathrm{eV}$.
2. Como $4,00\,\mathrm{eV} > 2,28\,\mathrm{eV}$, $K_{\max} = 4,00 - 2,28 = 1,72\,\mathrm{eV}$.
3. Potencial de corte: $V_0 = K_{\max}/e = 1,72\,\mathrm{V}$.

## Casos limites e validade

Quando $f \to f_0^+$, $K_{\max} \to 0$ e $V_0 \to 0$. No limite clássico de baixa frequência e alta intensidade ($hf \ll \phi$), a emissão por um único fóton cessa, embora pulsos laser intensos ainda possam promover ionização multifotônica ($n hf \ge \phi$). Em energias de raios X e raios gama ($hf \gg \phi$), o momento de recuo do fóton importa e o espalhamento Compton predomina sobre a absorção fotoelétrica.

### Erro comum

Os estudantes frequentemente calculam um $V_0$ negativo quando $hf < \phi$ ou afirmam que dobrar a intensidade dobra $K_{\max}$. Abaixo do limiar ($hf < \phi$), nenhum elétron é emitido; acima do limiar, dobrar a intensidade dobra a fotocorrente enquanto $V_0$ permanece fixo.

## Conceitos relacionados

Esta aula baseia-se em Gás de fótons e radiação de corpo negro de Planck e em Conservação da energia mecânica e pontos de retorno. Ela leva diretamente ao Espalhamento Compton e momento do fóton.
